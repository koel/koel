package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func FindOrganizationSetting(ctx context.Context, key, organizationID string) (*models.Setting, error) {
	return optional(model.Query[models.Setting]().
		WhereEq("key", key).
		WhereEq("organization_id", organizationID).
		First(ctx))
}
