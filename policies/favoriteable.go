package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/viewers"
)

// AccessFavoriteables allows what the access ability of each item does, for items of one type.
func AccessFavoriteables(itemType enums.FavoriteableType, ids []string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		return denyUnless(canAccessFavoriteables(ctx, user, itemType, ids))
	}
}

func canAccessFavoriteables(ctx context.Context, user *models.User, itemType enums.FavoriteableType, ids []string) (bool, error) {
	switch itemType {
	case enums.FavoritePodcast:
		return repositories.ArePodcastsSubscribedToBy(ctx, ids, *user)
	case enums.FavoriteRadioStation:
		return repositories.AreRadioStationsAccessibleBy(ctx, ids, *user)
	}

	viewer, err := viewers.Of(ctx, *user)
	if !viewer.IsPlus || err != nil {
		return err == nil, err
	}

	switch itemType {
	case enums.FavoriteAlbum:
		return repositories.AreAlbumsAccessibleBy(ctx, ids, viewer)
	case enums.FavoriteArtist:
		return repositories.AreArtistsAccessibleBy(ctx, ids, viewer)
	default:
		songs, err := repositories.GetSongsByIDs(ctx, ids)
		if err != nil {
			return false, err
		}

		return repositories.AreSongsAccessibleBy(ctx, songs, *user)
	}
}
