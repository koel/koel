// Package settings reads and changes what an organization sets up for its users.
package settings

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"

	"go.laravel.com/model"

	"app/models"
	"app/repositories"
	"app/values"
)

// read is the zero value without a stored value, and for one of another shape.
func read[T any](ctx context.Context, key, organizationID string) (T, error) {
	setting, err := repositories.FindOrganizationSetting(ctx, key, organizationID)
	if setting == nil || err != nil {
		return *new(T), err
	}

	var stored T
	if json.Unmarshal(setting.Value.V, &stored) != nil {
		return *new(T), nil
	}

	return stored, nil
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
