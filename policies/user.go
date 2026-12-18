package policies

import (
	"context"
	"net/http"

	"go.laravel.com/auth"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/users"
)

func UpdateUser(target *models.User) auth.Ability[models.User] {
	return managesUser(target)
}

func DestroyUser(target *models.User) auth.Ability[models.User] {
	return managesUser(target)
}

// Upload lets whoever manages songs upload in the community edition, and anyone but a guest, who has no library,
// on Koel Plus.
func Upload() auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		plus, err := isPlus(ctx)
		if err != nil {
			return err
		}

		if plus {
			return notGuest(ctx, user)
		}

		return denyUnless(hasPermission(ctx, user, enums.ManageSongs))
	}
}

func ActivateLicense() auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		manages, err := users.RulesOf(ctx).ManagesSettings(ctx, *user)
		if !manages || err != nil {
			return denyUnless(manages, err)
		}

		plus, err := isPlus(ctx)

		return denyUnless(!plus, err)
	}
}

// managesUser allows whoever manages users and whom the user rules let manage the target.
func managesUser(target *models.User) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		rights, err := UserRightsOf(ctx, *user)
		if err != nil {
			return err
		}

		targetRole, err := repositories.GetUserRole(ctx, *target)
		if err != nil {
			return err
		}

		return denyUnless(rights.Manages(ctx, *target, targetRole))
	}
}

// UserRights decides for many users with the manager's permission and role read once.
type UserRights struct {
	manager      models.User
	role         enums.Role
	managesUsers bool
	rules        services.UserRules
}

func UserRightsOf(ctx context.Context, user models.User) (UserRights, error) {
	managesUsers, err := hasPermission(ctx, &user, enums.ManageUsers)
	if !managesUsers || err != nil {
		return UserRights{manager: user}, err
	}

	role, err := repositories.GetUserRole(ctx, user)

	return UserRights{manager: user, role: role, managesUsers: true, rules: users.RulesOf(ctx)}, err
}

func (rights UserRights) Manages(ctx context.Context, target models.User, targetRole enums.Role) (bool, error) {
	if !rights.managesUsers {
		return false, nil
	}

	return rights.rules.ManagesUser(ctx, rights.manager, rights.role, target, targetRole)
}

func ManageUsers() auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		return denyPlainlyUnless(hasPermission(ctx, user, enums.ManageUsers))
	}
}

func UpdateSettings() auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		return denyPlainlyUnless(users.RulesOf(ctx).ManagesSettings(ctx, *user))
	}
}

// denyPlainlyUnless denies with the plain message koel-rust gives where no policy decides.
func denyPlainlyUnless(allowed bool, err error) error {
	if allowed || err != nil {
		return err
	}

	return auth.Deny(http.StatusText(http.StatusForbidden))
}
