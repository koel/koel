package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/repositories"
)

func AccessAlbum(album *models.Album) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		plus, err := isPlus(ctx)
		if !plus || err != nil {
			return err
		}

		publicMedia, err := includesPublicMedia(ctx, user)
		if err != nil {
			return err
		}

		accessible, err := repositories.IsAlbumAccessibleBy(ctx, *album, *user, publicMedia)
		if err != nil {
			return err
		}

		return auth.Allow(accessible)
	}
}

func UpdateAlbum(album *models.Album) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		plus, manages, err := updateRights(ctx, user)
		if err != nil {
			return err
		}

		return auth.Allow(CanUpdateAlbum(*user, *album, plus, manages))
	}
}

// CanUpdateAlbum decides for many albums with the license and the user's permission read once: only a standard
// album, by its owner on Koel Plus, or by anyone who manages songs in the community edition.
func CanUpdateAlbum(user models.User, album models.Album, isPlus, managesSongs bool) bool {
	if !album.IsStandard() {
		return false
	}

	if isPlus {
		return album.BelongsToUser(user)
	}

	return managesSongs
}

func MergeAlbums(source, target *models.Album) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		plus, manages, err := updateRights(ctx, user)
		if err != nil {
			return err
		}

		return auth.Allow(CanUpdateAlbum(*user, *source, plus, manages) && CanUpdateAlbum(*user, *target, plus, manages))
	}
}

func updateRights(ctx context.Context, user *models.User) (plus, manages bool, err error) {
	plus, err = isPlus(ctx)
	if err != nil {
		return false, false, err
	}

	manages, err = managesSongs(ctx, user, plus)

	return plus, manages, err
}
