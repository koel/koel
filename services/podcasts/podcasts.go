// Package podcasts subscribes users to podcasts, and keeps the podcasts and their episodes up to date with their
// feeds.
package podcasts

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/events"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/broadcasting"
	"app/services/safehttp"
	"app/services/searchindex"
	"app/services/tags"
	"app/support"
	"app/values"
)

const (
	appleLookupURL      = "https://itunes.apple.com/lookup"
	episodesAdded       = "podcast.episodes_added"
	timeBeforeObsolete  = 12 * time.Hour
	lastModifiedTimeout = 10 * time.Second
)

var (
	ErrAlreadySubscribed error = &subscribedError{}
	ErrAppleFeedNotFound       = errors.New("the podcast has no feed on Apple Podcasts")

	applePodcastsID = regexp.MustCompile(`/id(\d+)`)
)

type subscribedError struct{}

func (*subscribedError) Error() string { return "You have already subscribed to this podcast." }

func (*subscribedError) StatusCode() int { return http.StatusConflict }

type FeedError struct {
	URL string
}

func (err *FeedError) Error() string {
	return fmt.Sprintf("Failed to parse the podcast feed at %s.", err.URL)
}

// Add subscribes the user to the podcast of the feed, or of the Apple Podcasts page, and reports whether Koel didn't
// have the podcast yet.
func Add(ctx context.Context, address string, user models.User) (models.Podcast, bool, error) {
	feedURL, err := resolveFeedURL(ctx, address)
	if err != nil {
		return models.Podcast{}, false, err
	}

	existing, err := repositories.FindPodcastByURL(ctx, feedURL)
	if err != nil {
		return models.Podcast{}, false, err
	}

	if existing == nil {
		podcast, err := createFromFeed(ctx, feedURL, user)
		if err == nil {
			return podcast, true, nil
		}

		if db.IsUniqueViolation(err) {
			existing, err = repositories.FindPodcastByURL(ctx, feedURL)
		}

		if existing == nil {
			laravel.Report(ctx, err)

			return models.Podcast{}, false, &FeedError{feedURL}
		}
	}

	if _, err := RefreshObsolete(ctx, *existing); err != nil {
		laravel.Report(ctx, err)
	}

	return *existing, false, subscribe(ctx, user, existing.ID)
}

func resolveFeedURL(ctx context.Context, address string) (string, error) {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host != "podcasts.apple.com" && parsed.Host != "itunes.apple.com" {
		return address, nil
	}

	match := applePodcastsID.FindStringSubmatch(parsed.Path)
	if match == nil {
		return "", ErrAppleFeedNotFound
	}

	lookup, err := httpclient.QueryParam("id", match[1]).QueryParam("entity", "podcast").GetJSON[struct {
		Results []struct {
			FeedURL string `json:"feedUrl"`
		} `json:"results"`
	}](ctx, appleLookupURL)
	if err != nil {
		return "", err
	}

	if len(lookup.Results) == 0 || lookup.Results[0].FeedURL == "" {
		return "", ErrAppleFeedNotFound
	}

	return lookup.Results[0].FeedURL, nil
}

func createFromFeed(ctx context.Context, feedURL string, user models.User) (models.Podcast, error) {
	feed, err := fetchFeed(ctx, feedURL)
	if err != nil {
		return models.Podcast{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Podcast, error) {
		podcast := models.Podcast{
			URL:            feedURL,
			Link:           feed.link,
			Title:          feed.title,
			Image:          feed.image,
			Author:         feed.metadata.Author,
			Description:    feed.description,
			StoredMetadata: values.Lenient[values.PodcastMetadata]{V: feed.metadata},
			Categories:     values.Lenient[[]values.PodcastCategory]{V: feed.categories},
			Explicit:       feed.explicit,
			Language:       feed.language,
			AddedBy:        &user.ID,
			LastSyncedAt:   date.Now(ctx),
		}
		if err := model.Create(ctx, &podcast); err != nil {
			return podcast, err
		}

		if _, err := addNewEpisodes(ctx, podcast, feed.episodes); err != nil {
			return podcast, err
		}

		return podcast, model.Create(ctx, &models.PodcastSubscription{UserID: user.ID, PodcastID: podcast.ID})
	})
}

// subscribe locks the podcast, as the table doesn't refuse a second subscription itself.
func subscribe(ctx context.Context, user models.User, podcastID string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := repositories.LockPodcast(ctx, podcastID); err != nil {
			return err
		}

		subscribed, err := repositories.IsSubscribedToPodcast(ctx, user, podcastID)
		if err != nil {
			return err
		}

		if subscribed {
			return ErrAlreadySubscribed
		}

		return model.Create(ctx, &models.PodcastSubscription{UserID: user.ID, PodcastID: podcastID})
	})
}

// RefreshObsolete refreshes the podcast when it's obsolete, and reports whether it was.
func RefreshObsolete(ctx context.Context, podcast models.Podcast) (bool, error) {
	if !isObsolete(ctx, podcast) {
		return false, nil
	}

	return true, Refresh(ctx, podcast)
}

// isObsolete reports whether the podcast was synced over 12 hours ago, and its feed changed since or doesn't say.
func isObsolete(ctx context.Context, podcast models.Podcast) bool {
	if date.Now(ctx).Sub(podcast.LastSyncedAt).Abs() < timeBeforeObsolete {
		return false
	}

	response, err := services.From(ctx).SafeHTTP.Timeout(lastModifiedTimeout).Head(ctx, podcast.URL)
	if err != nil {
		slog.WarnContext(ctx, "Failed to check when a podcast feed changed", "url", podcast.URL, "error", err)

		return true
	}

	lastModified, err := http.ParseTime(response.Header.Get("Last-Modified"))

	return err != nil || lastModified.After(podcast.LastSyncedAt)
}

// Refresh takes over the feed's details and new episodes, unless it hasn't changed since the last sync.
func Refresh(ctx context.Context, podcast models.Podcast) error {
	feed, err := fetchFeed(ctx, podcast.URL)
	if err != nil {
		return err
	}

	if !feed.updatedAt.IsZero() && feed.updatedAt.Before(podcast.LastSyncedAt) {
		return nil
	}

	var hasNewEpisodes bool
	err = db.Transaction(ctx, func(ctx context.Context) error {
		podcast, err := repositories.LockPodcast(ctx, podcast.ID)
		if err != nil {
			return err
		}

		if hasNewEpisodes, err = addNewEpisodes(ctx, podcast, feed.episodes); err != nil {
			return err
		}

		return model.Update(ctx, &podcast, db.Values{
			"title":          feed.title,
			"description":    feed.description,
			"author":         feed.metadata.Author,
			"link":           feed.link,
			"language":       feed.language,
			"explicit":       feed.explicit,
			"image":          feed.image,
			"categories":     values.Lenient[[]values.PodcastCategory]{V: feed.categories},
			"metadata":       values.Lenient[values.PodcastMetadata]{V: feed.metadata},
			"last_synced_at": date.Now(ctx),
		})
	})
	if err != nil || !hasNewEpisodes {
		return err
	}

	return announceNewEpisodes(ctx, podcast)
}

func announceNewEpisodes(ctx context.Context, podcast models.Podcast) error {
	subscriptions, err := repositories.GetSubscriptionsToPodcastWithUsers(ctx, podcast.ID)
	if err != nil {
		return err
	}

	for _, subscription := range subscriptions {
		payload := map[string]any{"podcast_id": podcast.ID}
		if err := broadcasting.SendToUser(ctx, *subscription.User, episodesAdded, payload); err != nil {
			return err
		}
	}

	return nil
}

// addNewEpisodes leaves out episodes on hosts Koel doesn't fetch from, and reports whether it added any.
func addNewEpisodes(ctx context.Context, podcast models.Podcast, episodes []episode) (bool, error) {
	guids, err := repositories.GetEpisodeGUIDs(ctx, podcast.ID)
	if err != nil {
		return false, err
	}

	known := make(map[string]bool, len(guids))
	for _, guid := range guids {
		known[comparableGUID(guid)] = true
	}

	now := date.Now(ctx)
	var songs []models.Song
	for _, episode := range episodes {
		if known[comparableGUID(episode.guid)] {
			continue
		}

		if !safehttp.IsSafeURL(episode.enclosureURL) {
			slog.WarnContext(ctx, "Skipping a podcast episode with an unsafe enclosure URL",
				"title", episode.title, "url", episode.enclosureURL)

			continue
		}

		known[comparableGUID(episode.guid)] = true
		songs = append(songs, songOf(episode, podcast, now))
	}

	if len(songs) == 0 {
		return false, nil
	}

	if err := model.InsertMany(ctx, songs); err != nil {
		return false, err
	}

	return true, searchindex.SyncAfterCommit(ctx, songs)
}

// comparableGUID ignores case, as MySQL and MariaDB do when they refuse a GUID the podcast already has.
func comparableGUID(guid string) string {
	return strings.ToLower(guid)
}

func songOf(episode episode, podcast models.Podcast, now time.Time) models.Song {
	publishedAt := now
	if episode.publishedAt != nil {
		publishedAt = *episode.publishedAt
	}

	var length float64
	if episode.metadata.Duration != nil {
		length = float64(*episode.metadata.Duration)
	}

	return models.Song{
		ID:              str.UUID7(),
		StoredTitle:     episode.title,
		TitleSort:       support.SortTitle(episode.title),
		Length:          length,
		Path:            episode.enclosureURL,
		PathHash:        new(support.SimpleHash(episode.enclosureURL)),
		Mtime:           now.Unix(),
		IsPublic:        true,
		Disc:            1,
		PodcastID:       &podcast.ID,
		EpisodeGUID:     &episode.guid,
		EpisodeMetadata: &values.Lenient[values.EpisodeMetadata]{V: episode.metadata},
		CreatedAt:       &publishedAt,
		UpdatedAt:       &publishedAt,
	}
}

// Unsubscribe also deletes the podcast, in the background, when nobody else subscribes to it.
func Unsubscribe(ctx context.Context, user models.User, podcastID string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.PodcastSubscription]().
			WhereEq("user_id", user.ID).
			WhereEq("podcast_id", podcastID).
			Delete(ctx); err != nil {
			return err
		}

		if err := tags.RemoveUserTagsFromPodcast(ctx, user, podcastID); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.PodcastUnsubscribed{PodcastID: podcastID})
	})
}

func UnsubscribeFromAll(ctx context.Context, user models.User) error {
	podcastIDs, err := repositories.GetIDsOfPodcastsSubscribedToBy(ctx, user)
	if err != nil {
		return err
	}

	for _, podcastID := range podcastIDs {
		if err := Unsubscribe(ctx, user, podcastID); err != nil {
			return err
		}
	}

	return nil
}

// DeleteIfUnsubscribed deletes the podcast with its episodes, unless somebody subscribes to it.
func DeleteIfUnsubscribed(ctx context.Context, podcastID string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		podcast, err := repositories.LockPodcast(ctx, podcastID)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}

		hasSubscribers, err := repositories.HasPodcastSubscribers(ctx, podcastID)
		if hasSubscribers || err != nil {
			return err
		}

		episodeIDs, err := repositories.GetEpisodeIDs(ctx, podcastID)
		if err != nil {
			return err
		}

		episodes := make([]models.Song, len(episodeIDs))
		for i, id := range episodeIDs {
			episodes[i].ID = id
		}

		if err := model.Delete(ctx, &podcast); err != nil {
			return err
		}

		if err := searchindex.SyncAfterCommit(ctx, episodes); err != nil {
			return err
		}

		return db.AfterCommit(ctx, func(ctx context.Context) error {
			removeEpisodeFiles(ctx, episodeIDs)

			return nil
		})
	})
}

func removeEpisodeFiles(ctx context.Context, episodeIDs []string) {
	for _, id := range episodeIDs {
		if err := os.Remove(episodeFile(ctx, id)); err != nil && !os.IsNotExist(err) {
			slog.ErrorContext(ctx, "Failed to remove an episode's file", "id", id, "error", err)
		}
	}
}
