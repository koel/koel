package users

import (
	"context"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/enums"
	"app/mails"
	"app/models"
	"app/repositories"
	"app/services/emailchange"
	"app/services/images"
	"app/services/tokens"
)

var ErrProspect error = &web.Error{Status: http.StatusForbidden, Message: "Cannot update a user prospect."}

var avatarConfig = images.WritingConfig{Quality: images.DefaultWritingConfig.Quality, MaxWidth: 480}

// UserUpdate is what an admin changes about a user. Without a password, the current one stays.
type UserUpdate struct {
	Name     string
	Email    string
	Password *string
	Role     enums.Role
}

// ProfileUpdate is what users change about themselves. A null avatar removes the current one.
type ProfileUpdate struct {
	Name   string
	Email  string
	Avatar validation.Sometimes[*string]
}

// Update signs the user out everywhere when their password changes, and tells them about a new password and a new
// email address. The address of a user an SSO provider vouches for is the provider's to change, and so is the
// password of one a reverse proxy logs in.
func Update(ctx context.Context, user *models.User, update UserUpdate) error {
	if user.IsProspect() {
		return ErrProspect
	}

	if err := requireAvailableRole(ctx, update.Role); err != nil {
		return err
	}

	previousEmail := user.Email
	changes := db.Values{"name": update.Name}
	if !user.IsManagedBySSO() {
		changes["email"] = update.Email
	}

	changesPassword := update.Password != nil && *update.Password != "" && !user.IsLoggedInByProxy()
	if changesPassword {
		hashed, err := hash.Make(ctx, *update.Password)
		if err != nil {
			return err
		}
		changes["password"] = hashed
	}

	if err := applyUpdate(ctx, user, changes, update.Role, changesPassword); err != nil {
		return err
	}

	if changesPassword {
		if err := emailchange.Cancel(ctx, *user); err != nil {
			return err
		}
		mails.NotifyPasswordChanged(ctx, *user)
	}

	if user.Email != previousEmail {
		mails.NotifyEmailChanged(ctx, *user, previousEmail)
	}

	return nil
}

func applyUpdate(ctx context.Context, user *models.User, changes db.Values, role enums.Role, signsOut bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, user, changes); err != nil {
			return err
		}

		currentRole, err := repositories.GetUserRole(ctx, *user)
		if err != nil {
			return err
		}

		if currentRole != role {
			if err := syncRole(ctx, *user, role); err != nil {
				return err
			}
		}

		if !signsOut {
			return nil
		}

		return tokens.DestroyAll(ctx, *user)
	})
}

// UpdateOwnProfile keeps the current email address until the new one is confirmed, when Koel can send mail.
func UpdateOwnProfile(ctx context.Context, user *models.User, update ProfileUpdate) error {
	if user.IsProspect() {
		return ErrProspect
	}

	avatar, err := storeAvatar(ctx, update.Avatar)
	if err != nil {
		return err
	}

	changes := db.Values{"name": update.Name, "avatar": avatar}
	needsConfirmation := emailchange.NeedsConfirmation(ctx, *user, update.Email)
	if !needsConfirmation && !user.IsManagedBySSO() {
		changes["email"] = update.Email
	}

	if err := model.Update(ctx, user, changes); err != nil {
		return err
	}

	if !needsConfirmation {
		return nil
	}

	return emailchange.Request(ctx, *user, update.Email)
}

func storeAvatar(ctx context.Context, avatar validation.Sometimes[*string]) (validation.Sometimes[*string], error) {
	if !avatar.Present || avatar.Value == nil || *avatar.Value == "" {
		return validation.Sometimes[*string]{Present: avatar.Present}, nil
	}

	fileName, err := images.StoreBase64(ctx, *avatar.Value, avatarConfig)

	return validation.Sometimes[*string]{Value: &fileName, Present: true}, err
}

func RegenerateSubsonicAPIKey(ctx context.Context, user *models.User) error {
	key := models.NewSubsonicAPIKey(ctx)

	return model.Update(ctx, user, db.Values{"subsonic_api_key": key.Encrypted, "subsonic_api_key_hash": key.Hash})
}
