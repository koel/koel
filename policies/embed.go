package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// Embed lets anyone but guests put what they may access on another site.
func Embed(access auth.Ability[models.User]) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if err := notGuest(ctx, user); err != nil {
			return err
		}

		return access(ctx, user)
	}
}
