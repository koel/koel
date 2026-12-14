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
	"app/services"
	"app/services/license"
)

const (
	FirstAdminName     = "Koel"
	FirstAdminEmail    = "admin@koel.dev"
	FirstAdminPassword = "KoelIsCool"
)

type NewUser struct {
	Name     string
	Email    string
	Password string
	Role     enums.Role
}

// DefaultOrganization is the organization every user of a Koel installation belongs to.
func DefaultOrganization(ctx context.Context) (models.Organization, error) {
	organization, _, err := model.FirstOrCreate[models.Organization](ctx,
		map[string]any{"slug": "koel"},
		map[string]any{"name": "Koel"},
	)

	return organization, err
}

// VisitedOrganization is the one whose brand a visitor sees, and that a new user of a single sign-on provider joins.
func VisitedOrganization(ctx context.Context) (models.Organization, error) {
	if find := services.From(ctx).VisitedOrganization; find != nil {
		return find(ctx)
	}

	return DefaultOrganization(ctx)
}

// GetOrCreateFirstAdmin is the longest-serving admin, or a new one with Koel's default credentials when there is none.
func GetOrCreateFirstAdmin(ctx context.Context) (models.User, error) {
	organization, err := DefaultOrganization(ctx)
	if err != nil {
		return models.User{}, err
	}

	admin, err := repositories.FindFirstAdminInOrganization(ctx, organization.ID)
	if err != nil {
		return models.User{}, err
	}

	if admin != nil {
		return *admin, nil
	}

	return Create(ctx, NewUser{
		Name:     FirstAdminName,
		Email:    FirstAdminEmail,
		Password: FirstAdminPassword,
		Role:     enums.RoleAdmin,
	}, organization.ID)
}

func Create(ctx context.Context, details NewUser, organizationID string) (models.User, error) {
	password, err := hash.Make(ctx, details.Password)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{
		Name:           details.Name,
		Email:          details.Email,
		Password:       &password,
		OrganizationID: organizationID,
	}

	err = CreateWithRole(ctx, &user, details.Role)

	return user, err
}

// CreateWithRole makes the user the owner of their organization when no one is yet.
func CreateWithRole(ctx context.Context, user *models.User, role enums.Role) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := CreateMember(ctx, user, role); err != nil {
			return err
		}

		_, err := model.Query[models.Organization]().
			WhereEq("id", user.OrganizationID).
			WhereNull("owner_id").
			Update(ctx, db.Values{"owner_id": user.ID})

		return err
	})
}

// CreateMember leaves the organization's ownership alone.
func CreateMember(ctx context.Context, user *models.User, role enums.Role) error {
	if err := requireAvailableRole(ctx, role); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, user); err != nil {
			return err
		}

		return syncRole(ctx, *user, role)
	})
}

func ChangeRole(ctx context.Context, user models.User, role enums.Role) error {
	if err := requireAvailableRole(ctx, role); err != nil {
		return err
	}

	return syncRole(ctx, user, role)
}

func requireAvailableRole(ctx context.Context, role enums.Role) error {
	plus, err := services.IsPlus(ctx)
	if err != nil {
		return err
	}

	if !role.IsAvailable(plus) {
		return license.ErrPlusRequired
	}

	return nil
}

func syncRole(ctx context.Context, user models.User, role enums.Role) error {
	stored, err := repositories.GetRoleByName(ctx, role)
	if err != nil {
		return err
	}

	_, err = model.Sync(ctx, &user, "roles", []int64{stored.ID})

	return err
}
