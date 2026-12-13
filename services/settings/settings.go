// Package settings reads and changes what an organization sets up for its users.
package settings

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"reflect"

	"go.laravel.com/model"

	"app/models"
	"app/repositories"
	"app/values"
)

// read leaves the target at its zero value without a stored value, and for one of another shape.
func read(ctx context.Context, key, organizationID string, target any) error {
	setting, err := repositories.FindOrganizationSetting(ctx, key, organizationID)
	if setting == nil || err != nil {
		return err
	}

	if json.Unmarshal(setting.Value.V, target) != nil {
		reflect.ValueOf(target).Elem().SetZero()
	}

	return nil
}

func write(ctx context.Context, key, organizationID string, value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}

	_, _, err = model.UpdateOrCreate[models.Setting](ctx,
		map[string]any{"key": key, "organization_id": organizationID},
		map[string]any{"value": values.Lenient[jsontext.Value]{V: encoded}},
	)

	return err
}
