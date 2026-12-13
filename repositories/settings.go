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

func GetInstallSettings(ctx context.Context) ([]models.Setting, error) {
	return model.Query[models.Setting]().WhereNull("organization_id").Get(ctx)
}

func FindThemeOfUser(ctx context.Context, user models.User, id string) (*models.Theme, error) {
	return optional(model.Query[models.Theme]().WhereEq("user_id", user.ID).WhereEq("id", id).First(ctx))
}

func GetThemesOfUser(ctx context.Context, user models.User) ([]models.Theme, error) {
	return model.Query[models.Theme]().WhereEq("user_id", user.ID).OrderByDesc("created_at").OrderByDesc("id").Get(ctx)
}

func GetTheme(ctx context.Context, id string) (models.Theme, error) {
	return orModelNotFound(model.Query[models.Theme]().Find(ctx, id))
}
