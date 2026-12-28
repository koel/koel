package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const podcastsPerPage = 60

// GetPodcastSubscription is the viewer's subscription to the podcast, with the podcast as the viewer sees it.
func GetPodcastSubscription(ctx context.Context, viewer Viewer, podcastID string) (models.PodcastSubscription, error) {
	return subscriptionsWithDetails(viewer).WhereEq("podcast_id", podcastID).First(ctx)
}

func subscriptionsWithDetails(viewer Viewer) *model.Builder[models.PodcastSubscription] {
	return model.Query[models.PodcastSubscription]().
		Scope(ofUser[models.PodcastSubscription](viewer.User)).
		With("podcast").
		WithWhere("podcast.favorites", ofUser[models.Favorite](viewer.User)).
		WithWhere("podcast.ratings", ofUser[models.Rating](viewer.User))
}

func FindPodcastSubscription(ctx context.Context, user models.User, podcastID string) (*models.PodcastSubscription, error) {
	return optional(model.Query[models.PodcastSubscription]().
		WhereEq("user_id", user.ID).
		WhereEq("podcast_id", podcastID).
		First(ctx))
}

func FindSubscribedPodcast(ctx context.Context, user models.User, id string) (*models.Podcast, error) {
	return optional(model.Query[models.Podcast]().WhereExists(subscriptionToPodcast(user)).Find(ctx, id))
}

func GetSubscribedPodcasts(ctx context.Context, user models.User) ([]models.Podcast, error) {
	return model.Query[models.Podcast]().WhereExists(subscriptionToPodcast(user)).OrderBy("title").OrderBy("id").Get(ctx)
}

func subscriptionToPodcast(user models.User) *db.Query {
	return db.Table("podcast_user").
		WhereColumn("podcast_user.podcast_id", "=", "podcasts.id").
		WhereEq("podcast_user.user_id", user.ID)
}

func CountPodcastSubscriptionsOfViewer(ctx context.Context, viewer Viewer) (int, error) {
	return model.Query[models.PodcastSubscription]().WhereEq("user_id", viewer.ID).Count(ctx)
}

func CountEpisodesOfViewer(ctx context.Context, viewer Viewer) (int, error) {
	return model.Query[models.Song]().WhereExists(subscriptionToPodcastOfSong(viewer.User)).Count(ctx)
}

func FindPodcast(ctx context.Context, id string) (models.Podcast, error) {
	return model.Find[models.Podcast](ctx, id)
}

func FindPodcastByURL(ctx context.Context, url string) (*models.Podcast, error) {
	return optional(model.Query[models.Podcast]().WhereEq("url", url).First(ctx))
}

// LockPodcast keeps other transactions from locking the podcast until this one ends. It comes before any other read,
// as LockUser does.
func LockPodcast(ctx context.Context, id string) (models.Podcast, error) {
	return model.Query[models.Podcast]().LockForUpdate().Find(ctx, id)
}

func GetAllPodcasts(ctx context.Context) ([]models.Podcast, error) {
	return model.Query[models.Podcast]().Get(ctx)
}

// GetPodcastSubscriptions is the viewer's subscriptions with the podcasts as the viewer sees them, or only the ones to
// favorite podcasts.
func GetPodcastSubscriptions(ctx context.Context, viewer Viewer, favoritesOnly bool) ([]models.PodcastSubscription, error) {
	subscriptions := subscriptionsWithDetails(viewer)
	if favoritesOnly {
		subscriptions = subscriptions.HasWhere("podcast.favorites", ofUser[models.Favorite](viewer.User))
	}

	return subscriptions.OrderBy("id").Get(ctx)
}

func GetRecentPodcastSubscriptions(ctx context.Context, viewer Viewer, limit int) ([]models.PodcastSubscription, error) {
	return subscriptionsWithDetails(viewer).OrderByDesc("created_at").OrderByDesc("id").Limit(limit).Get(ctx)
}

func GetIDsOfPodcastsSubscribedToBy(ctx context.Context, user models.User) ([]string, error) {
	return model.Query[models.PodcastSubscription]().WhereEq("user_id", user.ID).Pluck[string](ctx, "podcast_id")
}

func GetSubscriptionsToPodcastWithUsers(ctx context.Context, podcastID string) ([]models.PodcastSubscription, error) {
	return model.Query[models.PodcastSubscription]().With("user").WhereEq("podcast_id", podcastID).Get(ctx)
}

func HasPodcastSubscribers(ctx context.Context, podcastID string) (bool, error) {
	return model.Query[models.PodcastSubscription]().WhereEq("podcast_id", podcastID).Exists(ctx)
}

// GetEpisodesOfPodcast is the podcast's episodes as the viewer sees them, the newest first.
func GetEpisodesOfPodcast(ctx context.Context, viewer Viewer, podcastID string) ([]models.Song, error) {
	return playablesWithDetails(viewer).
		WhereEq("podcast_id", podcastID).
		OrderByDesc("created_at").
		OrderBy("id").
		Get(ctx)
}

// GetEpisodesOfPodcasts is the episodes of each podcast by its ID, the newest first.
func GetEpisodesOfPodcasts(ctx context.Context, podcastIDs []string) (map[string][]models.Song, error) {
	found, err := model.Query[models.Song]().
		WhereIn("podcast_id", podcastIDs).
		OrderByDesc("created_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	episodes := make(map[string][]models.Song, len(podcastIDs))
	for _, episode := range found {
		episodes[*episode.PodcastID] = append(episodes[*episode.PodcastID], episode)
	}

	return episodes, nil
}

func GetEpisodeIDs(ctx context.Context, podcastID string) ([]string, error) {
	return model.Query[models.Song]().WhereEq("podcast_id", podcastID).Pluck[string](ctx, "id")
}

func GetEpisodeGUIDs(ctx context.Context, podcastID string) ([]string, error) {
	return model.Query[models.Song]().
		WhereEq("podcast_id", podcastID).
		WhereNotNull("episode_guid").
		Pluck[string](ctx, "episode_guid")
}
