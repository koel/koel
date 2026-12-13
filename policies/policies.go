// Package policies decides what a user may do with Koel's records.
package policies

import (
	"context"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
)

func hasPermission(ctx context.Context, user *models.User, permission enums.Permission) (bool, error) {
	return repositories.UserHasPermission(ctx, *user, permission)
}

func isGuest(ctx context.Context, user *models.User) (bool, error) {
	role, err := repositories.GetUserRole(ctx, *user)

	return role == enums.RoleGuest, err
}

// managesSongs reports whether the user may manage every song, which only the community edition allows.
func managesSongs(ctx context.Context, user *models.User, isPlus bool) (bool, error) {
	if isPlus {
		return false, nil
	}

	return hasPermission(ctx, user, enums.ManageSongs)
}

// includesPublicMedia reports whether the user sees others' public media. Guests always do.
func includesPublicMedia(ctx context.Context, user *models.User) (bool, error) {
	if user.IncludesPublicMedia() {
		return true, nil
	}

	return isGuest(ctx, user)
}

func isPlus(ctx context.Context) (bool, error) {
	return services.IsPlus(ctx)
}
