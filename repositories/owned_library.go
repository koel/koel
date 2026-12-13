package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func GetIDsOfSongsOwnedBy(ctx context.Context, user models.User) ([]string, error) {
	return model.Query[models.Song]().WhereEq("owner_id", user.ID).Pluck[string](ctx, "id")
}

// GetIDsOfScannedSongsOwnedBy is the user's songs from the media folder, without their uploads.
func GetIDsOfScannedSongsOwnedBy(ctx context.Context, user models.User) ([]string, error) {
	return localSongs().
		WhereEq("owner_id", user.ID).
		WhereNotLike("path", "%__KOEL_UPLOADS_%", true).
		Pluck[string](ctx, "id")
}

func GetArtistsOwnedByUserButUsedByOthers(ctx context.Context, user models.User) ([]models.Artist, error) {
	return model.Query[models.Artist]().
		WhereEq("user_id", user.ID).
		WhereGroup(func(artists *model.Builder[models.Artist]) *model.Builder[models.Artist] {
			return artists.
				WhereHas("songs", ownedByOthersThan(user)).
				OrWhereHas("albums", func(albums *model.Builder[models.Album]) *model.Builder[models.Album] {
					return albums.WhereHas("songs", ownedByOthersThan(user))
				})
		}).
		Get(ctx)
}

func GetAlbumsOwnedByUserButUsedByOthers(ctx context.Context, user models.User) ([]models.Album, error) {
	return model.Query[models.Album]().WhereEq("user_id", user.ID).WhereHas("songs", ownedByOthersThan(user)).Get(ctx)
}

func ownedByOthersThan(user models.User) func(*model.Builder[models.Song]) *model.Builder[models.Song] {
	return func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
		return songs.WhereNe("owner_id", user.ID)
	}
}

func FindAlbumOfUserByArtistAndName(ctx context.Context, user models.User, artistID, name string) (*models.Album, error) {
	return optional(model.Query[models.Album]().
		WhereEq("user_id", user.ID).
		WhereEq("artist_id", artistID).
		WhereEq("name", name).
		First(ctx))
}
