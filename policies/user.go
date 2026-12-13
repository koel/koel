package policies

import (
	"context"
	"net/http"

	"go.laravel.com/auth"

	"app/enums"
	"app/models"
	"app/repositories"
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
		manages, err := hasPermission(ctx, user, enums.ManageSettings)
		if !manages || err != nil {
			return denyUnless(manages, err)
		}

		plus, err := isPlus(ctx)

		return denyUnless(!plus, err)
	}
}

// managesUser allows someone else in the user's organization who manages users, with a role that may manage the
// user's.
func managesUser(target *models.User) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		rights, err := UserRightsOf(ctx, *user)
		if err != nil {
			return err
		}

		targetRole, err := repositories.GetUserRole(ctx, *target)

		return denyUnless(rights.Manages(*target, targetRole), err)
	}
}

// UserRights decides for many users with the manager's permission and role read once.
type UserRights struct {
	manager      models.User
	role         enums.Role
	managesUsers bool
}

func UserRightsOf(ctx context.Context, user models.User) (UserRights, error) {
	managesUsers, err := hasPermission(ctx, &user, enums.ManageUsers)
	if !managesUsers || err != nil {
		return UserRights{manager: user}, err
	}

	role, err := repositories.GetUserRole(ctx, user)

	return UserRights{manager: user, role: role, managesUsers: true}, err
}

func (rights UserRights) Manages(target models.User, targetRole enums.Role) bool {
	return rights.managesUsers &&
		target.ID != rights.manager.ID &&
		target.OrganizationID == rights.manager.OrganizationID &&
		rights.role.CanManage(targetRole)
}

func ManageUsers() auth.Ability[models.User] {
	return permittedTo(enums.ManageUsers)
}

func UpdateSettings() auth.Ability[models.User] {
	return permittedTo(enums.ManageSettings)
}

// permittedTo denies with the plain message koel-rust gives where no policy decides.
func permittedTo(permission enums.Permission) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := hasPermission(ctx, user, permission)
		if allowed || err != nil {
			return err
		}

		return auth.Deny(http.StatusText(http.StatusForbidden))
	}
}
