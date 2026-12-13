package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func OwnDuplicateUpload(upload *models.DuplicateUpload) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(upload.UserID == user.ID)
	}
}

func BrowseFolder(folder *models.Folder) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if !folder.IsBrowsableBy(*user) {
			return auth.Deny("You do not have permission to browse this folder.")
		}

		return nil
	}
}

func DeletePasskey(passkey *models.Passkey) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(passkey.UserID == user.ID)
	}
}

func OwnPlaylistFolder(folder *models.PlaylistFolder) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(folder.OwnedBy(*user))
	}
}

func OwnTheme(theme *models.Theme) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(theme.UserID == user.ID)
	}
}
