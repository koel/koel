package policies

import (
	"context"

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
		if target.ID == user.ID || target.OrganizationID != user.OrganizationID {
			return auth.Allow(false)
		}

		manages, err := hasPermission(ctx, user, enums.ManageUsers)
		if !manages || err != nil {
			return denyUnless(manages, err)
		}

		role, err := repositories.GetUserRole(ctx, *user)
		if err != nil {
			return err
		}

		targetRole, err := repositories.GetUserRole(ctx, *target)

		return denyUnless(role.CanManage(targetRole), err)
	}
}

func UpdateSettings() auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		return denyUnless(hasPermission(ctx, user, enums.ManageSettings))
	}
}
