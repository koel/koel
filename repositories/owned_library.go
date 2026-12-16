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
				HasWhere("songs", ownedByOthersThan(user)).
				OrHasWhere("albums", func(albums *model.Builder[models.Album]) *model.Builder[models.Album] {
					return albums.HasWhere("songs", ownedByOthersThan(user))
				})
		}).
		Get(ctx)
}

func GetAlbumsOwnedByUserButUsedByOthers(ctx context.Context, user models.User) ([]models.Album, error) {
	return model.Query[models.Album]().WhereEq("user_id", user.ID).HasWhere("songs", ownedByOthersThan(user)).Get(ctx)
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

// LibraryIDs is rows that hold only their IDs.
type LibraryIDs struct {
	Songs         []models.Song
	Albums        []models.Album
	Artists       []models.Artist
	RadioStations []models.RadioStation
}

// GetLibraryDeletedAlongWithUser is what the foreign keys delete once the user goes: their artists, albums, songs and
// radio stations, and whatever belongs to those artists and albums.
func GetLibraryDeletedAlongWithUser(ctx context.Context, user models.User) (LibraryIDs, error) {
	artistsOfUser := func(artists *model.Builder[models.Artist]) *model.Builder[models.Artist] {
		return artists.WhereEq("user_id", user.ID)
	}
	albumsOfUser := func(albums *model.Builder[models.Album]) *model.Builder[models.Album] {
		return albums.WhereGroup(func(albums *model.Builder[models.Album]) *model.Builder[models.Album] {
			return albums.WhereEq("user_id", user.ID).OrHasWhere("artist", artistsOfUser)
		})
	}

	var library LibraryIDs
	var err error

	library.Songs, err = model.Query[models.Song]().
		WhereEq("owner_id", user.ID).
		OrHasWhere("artist", artistsOfUser).
		OrHasWhere("album", albumsOfUser).
		Select("id").
		Get[models.Song](ctx)
	if err != nil {
		return library, err
	}

	library.Albums, err = model.Query[models.Album]().Scope(albumsOfUser).Select("id").Get[models.Album](ctx)
	if err != nil {
		return library, err
	}

	library.Artists, err = model.Query[models.Artist]().Scope(artistsOfUser).Select("id").Get[models.Artist](ctx)
	if err != nil {
		return library, err
	}

	library.RadioStations, err = model.Query[models.RadioStation]().
		WhereEq("user_id", user.ID).
		Select("id").
		Get[models.RadioStation](ctx)

	return library, err
}
