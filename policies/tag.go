package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/enums"
	"app/models"
)

func OwnTag(tag *models.Tag) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(tag.OwnedBy(*user))
	}
}

// AccessTaggables allows what the access ability of each item does, for items of one type.
func AccessTaggables(itemType enums.TaggableType, ids []string) auth.Ability[models.User] {
	return AccessFavoriteables(enums.FavoriteableType(itemType), ids)
}
