package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
	"app/services"
)

// Viewer is a user with what decides which songs, albums and artists they see.
type Viewer struct {
	models.User
	IsPlus              bool
	IncludesPublicMedia bool
}

// ViewerOf reads the license, and whether the user sees others' public media, which guests always do.
func ViewerOf(ctx context.Context, user models.User) (Viewer, error) {
	isPlus, err := services.IsPlus(ctx)
	if err != nil {
		return Viewer{}, err
	}

	viewer := Viewer{User: user, IsPlus: isPlus, IncludesPublicMedia: user.IncludesPublicMedia()}
	if viewer.IncludesPublicMedia {
		return viewer, nil
	}

	role, err := GetUserRole(ctx, user)
	viewer.IncludesPublicMedia = role == enums.RoleGuest

	return viewer, err
}

func accessibleSongs(viewer Viewer) func(*model.Builder[models.Song]) *model.Builder[models.Song] {
	return func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
		if !viewer.IsPlus {
			return songs
		}

		return songs.WhereGroup(func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
			return songs.
				WhereExists(subscriptionToPodcastOfSong(viewer.User)).
				OrWhereGroup(func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
					return songs.WhereNull("podcast_id").WhereGroup(ownOrShared(viewer))
				})
		})
	}
}

func ownOrShared(viewer Viewer) func(*model.Builder[models.Song]) *model.Builder[models.Song] {
	return func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
		songs = songs.WhereEq("owner_id", viewer.ID)
		if !viewer.IncludesPublicMedia {
			return songs
		}

		return songs.OrWhereGroup(sharedWith(viewer.User))
	}
}

func accessibleAlbums(viewer Viewer) func(*model.Builder[models.Album]) *model.Builder[models.Album] {
	return func(albums *model.Builder[models.Album]) *model.Builder[models.Album] {
		if !viewer.IsPlus {
			return albums
		}

		return albums.WhereGroup(func(albums *model.Builder[models.Album]) *model.Builder[models.Album] {
			albums = albums.WhereEq("user_id", viewer.ID)
			if !viewer.IncludesPublicMedia {
				return albums
			}

			return albums.OrWhereHas("songs", sharedWith(viewer.User))
		})
	}
}

func accessibleArtists(viewer Viewer) func(*model.Builder[models.Artist]) *model.Builder[models.Artist] {
	return func(artists *model.Builder[models.Artist]) *model.Builder[models.Artist] {
		if !viewer.IsPlus {
			return artists
		}

		return artists.WhereGroup(func(artists *model.Builder[models.Artist]) *model.Builder[models.Artist] {
			artists = artists.WhereEq("user_id", viewer.ID)
			if !viewer.IncludesPublicMedia {
				return artists
			}

			return artists.
				OrWhereHas("songs", sharedWith(viewer.User)).
				OrWhereHas("albums", func(albums *model.Builder[models.Album]) *model.Builder[models.Album] {
					return albums.WhereHas("songs", sharedWith(viewer.User))
				})
		})
	}
}

func subscriptionToPodcastOfSong(user models.User) *db.Query {
	return db.Table("podcast_user").
		WhereColumn("podcast_user.podcast_id", "=", "songs.podcast_id").
		WhereEq("podcast_user.user_id", user.ID)
}

func ofUser[T any](user models.User) func(*model.Builder[T]) *model.Builder[T] {
	return func(rows *model.Builder[T]) *model.Builder[T] { return rows.WhereEq("user_id", user.ID) }
}
