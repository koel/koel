package repositories

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// IsSongAccessibleBy reports whether an episode's podcast has the user's subscription, or the song is the user's,
// or another member of the user's organization made it public.
func IsSongAccessibleBy(ctx context.Context, song models.Song, user models.User) (bool, error) {
	if song.PodcastID != nil {
		return IsSubscribedToPodcast(ctx, user, *song.PodcastID)
	}

	if song.OwnerID == nil || !song.IsPublic && *song.OwnerID != user.ID {
		return false, nil
	}

	if *song.OwnerID == user.ID {
		return true, nil
	}

	return model.Query[models.User]().
		WhereEq("id", *song.OwnerID).
		WhereEq("organization_id", user.OrganizationID).
		Exists(ctx)
}

// IsAlbumAccessibleBy reports whether the album is the user's, or holds public songs of others in the user's
// organization that the user includes.
func IsAlbumAccessibleBy(ctx context.Context, album models.Album, user models.User, includesPublicMedia bool) (bool, error) {
	if album.UserID == user.ID {
		return true, nil
	}

	if !includesPublicMedia {
		return false, nil
	}

	return model.Query[models.Album]().
		WhereEq("id", album.ID).
		WhereHas("songs", sharedWith(user)).
		Exists(ctx)
}

// IsArtistAccessibleBy reports whether the artist is the user's, or has songs or albums with public songs of others
// in the user's organization that the user includes.
func IsArtistAccessibleBy(ctx context.Context, artist models.Artist, user models.User, includesPublicMedia bool) (bool, error) {
	if artist.UserID == user.ID {
		return true, nil
	}

	if !includesPublicMedia {
		return false, nil
	}

	return model.Query[models.Artist]().
		WhereEq("id", artist.ID).
		WhereGroup(func(artists *model.Builder[models.Artist]) *model.Builder[models.Artist] {
			return artists.
				WhereHas("songs", sharedWith(user)).
				OrWhereHas("albums", func(albums *model.Builder[models.Album]) *model.Builder[models.Album] {
					return albums.WhereHas("songs", sharedWith(user))
				})
		}).
		Exists(ctx)
}

func sharedWith(user models.User) func(*model.Builder[models.Song]) *model.Builder[models.Song] {
	return func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
		return songs.
			WhereEq("is_public", true).
			WhereNe("owner_id", user.ID).
			WhereHas("owner", func(owners *model.Builder[models.User]) *model.Builder[models.User] {
				return owners.WhereEq("organization_id", user.OrganizationID)
			})
	}
}

func IsSubscribedToPodcast(ctx context.Context, user models.User, podcastID string) (bool, error) {
	return model.Query[models.PodcastSubscription]().
		WhereEq("user_id", user.ID).
		WhereEq("podcast_id", podcastID).
		Exists(ctx)
}

// IsSongQueuedForSessionMember reports whether a Listen Together session the user is a member of, and that isn't
// idle, queues the song.
func IsSongQueuedForSessionMember(ctx context.Context, songID string, user models.User, now time.Time) (bool, error) {
	return model.Query[models.ListeningSession]().
		WhereGt("active_at", now.Add(-models.ListeningSessionIdleTime)).
		WhereHas("members", func(members *model.Builder[models.User]) *model.Builder[models.User] {
			return members.WhereEq("users.id", user.ID)
		}).
		WhereHas("songs", func(songs *model.Builder[models.ListeningSessionSong]) *model.Builder[models.ListeningSessionSong] {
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
