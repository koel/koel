package policies

import (
	"context"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
)

// IsLockedInDemo reports whether the user may not do what the demo turns off, which is everyone but admins.
func IsLockedInDemo(ctx context.Context, user models.User) (bool, error) {
	if !services.From(ctx).Koel.IsDemo {
		return false, nil
	}

	role, err := repositories.GetUserRole(ctx, user)

	return role != enums.RoleAdmin, err
}
