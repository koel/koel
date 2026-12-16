package repositories

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// AreSongsAccessibleBy reports whether each episode's podcast has the user's subscription, and each song is the
// user's, or another member of the user's organization made it public.
func AreSongsAccessibleBy(ctx context.Context, songs []models.Song, user models.User) (bool, error) {
	var podcastIDs []string
	var otherOwnerIDs []int64
	for _, song := range songs {
		switch {
		case song.PodcastID != nil:
			podcastIDs = append(podcastIDs, *song.PodcastID)
		case song.OwnerID == nil || !song.IsPublic && *song.OwnerID != user.ID:
			return false, nil
		case *song.OwnerID != user.ID:
			otherOwnerIDs = append(otherOwnerIDs, *song.OwnerID)
		}
	}

	subscribed, err := isSubscribedToPodcasts(ctx, user, podcastIDs)
	if !subscribed || err != nil {
		return false, err
	}

	slices.Sort(otherOwnerIDs)
	otherOwnerIDs = slices.Compact(otherOwnerIDs)
	members, err := model.Query[models.User]().
		WhereIn("id", otherOwnerIDs).
		WhereEq("organization_id", user.OrganizationID).
		Count(ctx)

	return members == len(otherOwnerIDs), err
}

// IsAlbumAccessibleBy reports whether the album is the viewer's, or holds public songs of others in the viewer's
// organization that the viewer includes.
func IsAlbumAccessibleBy(ctx context.Context, album models.Album, viewer Viewer) (bool, error) {
	if album.BelongsToUser(viewer.User) {
		return true, nil
	}

	return model.Query[models.Album]().WhereEq("id", album.ID).Scope(accessibleAlbums(viewer)).Exists(ctx)
}

// IsArtistAccessibleBy reports whether the artist is the viewer's, or has songs or albums with public songs of
// others in the viewer's organization that the viewer includes.
func IsArtistAccessibleBy(ctx context.Context, artist models.Artist, viewer Viewer) (bool, error) {
	if artist.BelongsToUser(viewer.User) {
		return true, nil
	}

	return model.Query[models.Artist]().WhereEq("id", artist.ID).Scope(accessibleArtists(viewer)).Exists(ctx)
}

func sharedWith(user models.User) func(*model.Builder[models.Song]) *model.Builder[models.Song] {
	return func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
		return songs.
			WhereEq("is_public", true).
			WhereNe("owner_id", user.ID).
			HasWhere("owner", func(owners *model.Builder[models.User]) *model.Builder[models.User] {
				return owners.WhereEq("organization_id", user.OrganizationID)
			})
	}
}

func IsSubscribedToPodcast(ctx context.Context, user models.User, podcastID string) (bool, error) {
	return isSubscribedToPodcasts(ctx, user, []string{podcastID})
}

func isSubscribedToPodcasts(ctx context.Context, user models.User, podcastIDs []string) (bool, error) {
	slices.Sort(podcastIDs)
	podcastIDs = slices.Compact(podcastIDs)
	subscriptions, err := model.Query[models.PodcastSubscription]().
		WhereEq("user_id", user.ID).
		WhereIn("podcast_id", podcastIDs).
		CountDistinct(ctx, "podcast_id")

	return subscriptions == len(podcastIDs), err
}

// IsSongQueuedForSessionMember reports whether a Listen Together session the user is a member of, and that isn't
// idle, queues the song.
func IsSongQueuedForSessionMember(ctx context.Context, songID string, user models.User, now time.Time) (bool, error) {
	return model.Query[models.ListeningSession]().
		WhereGt("active_at", now.Add(-models.ListeningSessionIdleTime)).
		HasWhere("members", func(members *model.Builder[models.User]) *model.Builder[models.User] {
			return members.WhereEq("users.id", user.ID)
		}).
		HasWhere("songs", func(songs *model.Builder[models.ListeningSessionSong]) *model.Builder[models.ListeningSessionSong] {
			return songs.WhereEq("song_id", songID)
		}).
		Exists(ctx)
}

func GetAlbumsOfArtistID(ctx context.Context, artistID string) ([]models.Album, error) {
	return model.Query[models.Album]().WhereEq("artist_id", artistID).Get(ctx)
}

func IsRadioStationOwnerInOrganization(ctx context.Context, station models.RadioStation, organizationID string) (bool, error) {
	return model.Query[models.User]().
		WhereEq("id", station.UserID).
		WhereEq("organization_id", organizationID).
		Exists(ctx)
}
