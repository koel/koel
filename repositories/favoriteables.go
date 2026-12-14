package repositories

import (
	"context"
	"slices"

	"go.laravel.com/model"

	"app/enums"
	"app/models"
)

// GetIDsOfFavoriteables is the IDs among the given ones that name an item of the type, in the order given.
func GetIDsOfFavoriteables(ctx context.Context, itemType enums.FavoriteableType, ids []string) ([]string, error) {
	switch itemType {
	case enums.FavoriteAlbum:
		return pluckExistingIDs(ctx, model.Query[models.Album](), ids)
	case enums.FavoriteArtist:
		return pluckExistingIDs(ctx, model.Query[models.Artist](), ids)
	case enums.FavoritePodcast:
		return pluckExistingIDs(ctx, model.Query[models.Podcast](), ids)
	case enums.FavoriteRadioStation:
		return pluckExistingIDs(ctx, model.Query[models.RadioStation](), ids)
	default:
		return pluckExistingIDs(ctx, model.Query[models.Song](), ids)
	}
}

func pluckExistingIDs[T any](ctx context.Context, rows *model.Builder[T], ids []string) ([]string, error) {
	exists := make(map[string]bool, len(ids))
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		found, err := rows.WhereIn("id", chunk).Pluck[string](ctx, "id")
		if err != nil {
			return nil, err
		}

		for _, id := range found {
			exists[id] = true
		}
	}

	var existing []string
	for _, id := range ids {
		if exists[id] {
			existing = append(existing, id)
			delete(exists, id)
		}
	}

	return existing, nil
}

// AreAlbumsAccessibleBy is IsAlbumAccessibleBy for several albums at once.
func AreAlbumsAccessibleBy(ctx context.Context, ids []string, viewer Viewer) (bool, error) {
	return areAllAmong(ctx, model.Query[models.Album]().Scope(accessibleAlbums(viewer)), ids)
}

// AreArtistsAccessibleBy is IsArtistAccessibleBy for several artists at once.
func AreArtistsAccessibleBy(ctx context.Context, ids []string, viewer Viewer) (bool, error) {
	return areAllAmong(ctx, model.Query[models.Artist]().Scope(accessibleArtists(viewer)), ids)
}

func ArePodcastsSubscribedToBy(ctx context.Context, ids []string, user models.User) (bool, error) {
	return isSubscribedToPodcasts(ctx, user, slices.Clone(ids))
}

// AreRadioStationsAccessibleBy reports whether each station is the user's own, or a public one of their organization,
// even when the user leaves others' public media out of their lists.
func AreRadioStationsAccessibleBy(ctx context.Context, ids []string, user models.User) (bool, error) {
	viewer := Viewer{User: user, IncludesPublicMedia: true}

	return areAllAmong(ctx, model.Query[models.RadioStation]().Scope(accessibleRadioStations(viewer)), ids)
}

func areAllAmong[T any](ctx context.Context, rows *model.Builder[T], ids []string) (bool, error) {
	count, err := countByIDs(ctx, rows, ids)

	return count == len(ids), err
}

// GetFavoriteSongIDs is the IDs among the given ones that name the user's favorite songs or episodes.
func GetFavoriteSongIDs(ctx context.Context, user models.User, ids []string) ([]string, error) {
	var favorites []string
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		found, err := model.Query[models.Favorite]().
			WhereEq("user_id", user.ID).
			WhereEq("favoriteable_type", enums.FavoritePlayable).
			WhereIn("favoriteable_id", chunk).
			Pluck[string](ctx, "favoriteable_id")
		if err != nil {
			return nil, err
		}
		favorites = append(favorites, found...)
	}

	return favorites, nil
}

// LockUser keeps other transactions from locking the user until this one ends. It comes before any other read, since
// MariaDB shows a transaction the rows as they were at its first one.
func LockUser(ctx context.Context, id int64) error {
	_, err := model.Query[models.User]().LockForUpdate().Find(ctx, id)

	return err
}
