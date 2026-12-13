// Package users holds what Koel does with users outside of logging in.
package users

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/sso"
)

const (
	firstAdminName     = "Koel"
	firstAdminEmail    = "admin@koel.dev"
	firstAdminPassword = "KoelIsCool"
)

// DefaultOrganization is the organization every user of a Koel installation belongs to.
func DefaultOrganization(ctx context.Context) (models.Organization, error) {
	organization, _, err := model.FirstOrCreate[models.Organization](ctx,
		map[string]any{"slug": "koel"},
		map[string]any{"name": "Koel"},
	)

	return organization, err
}

// GetOrCreateFirstAdmin is the longest-serving admin, or a new one with Koel's default credentials when there is none.
func GetOrCreateFirstAdmin(ctx context.Context) (models.User, error) {
	organization, err := DefaultOrganization(ctx)
	if err != nil {
		return models.User{}, err
	}

	admin, err := repositories.FindFirstAdminInOrganization(ctx, organization.ID)
	if admin != nil || err != nil {
		return valueOf(admin), err
	}

	password, err := hash.Make(ctx, firstAdminPassword)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{
		Name:           firstAdminName,
		Email:          firstAdminEmail,
		Password:       &password,
		OrganizationID: organization.ID,
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.User, error) {
		if err := model.Create(ctx, &user); err != nil {
			return models.User{}, err
		}

		if _, err := model.Query[models.Organization]().
			WhereEq("id", organization.ID).
			WhereNull("owner_id").
			Update(ctx, map[string]any{"owner_id": user.ID}); err != nil {
			return models.User{}, err
		}

		return user, sso.SyncRole(ctx, user, enums.RoleAdmin)
	})
}

func valueOf(user *models.User) models.User {
	if user == nil {
		return models.User{}
	}

	return *user
}
