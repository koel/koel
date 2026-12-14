// Package viewers finds out what decides which songs, albums and artists a user sees.
package viewers

import (
	"context"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
)

// Of reads the license, and whether the user sees others' public media, which guests always do.
func Of(ctx context.Context, user models.User) (repositories.Viewer, error) {
	isPlus, err := services.IsPlus(ctx)
	if err != nil {
		return repositories.Viewer{}, err
	}

	viewer := repositories.Viewer{User: user, IsPlus: isPlus, IncludesPublicMedia: user.IncludesPublicMedia()}
	if viewer.IncludesPublicMedia {
		return viewer, nil
	}

	role, err := repositories.GetUserRole(ctx, user)
	viewer.IncludesPublicMedia = role == enums.RoleGuest

	return viewer, err
}
