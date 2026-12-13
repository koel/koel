// Package license tells whether the install runs Koel Plus, and activates and deactivates its license. Licenses are
// checked with licenses.koel.dev, which speaks Lemon Squeezy's license API and accepts Polar's keys too.
package license

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
)

type Service interface {
	IsPlus(ctx context.Context) (bool, error)
}

// Stored follows the status of the stored license.
type Stored struct{}

func (Stored) IsPlus(ctx context.Context) (bool, error) {
	status, err := CurrentStatus(ctx)

	return status.Kind == enums.LicenseValid, err
}

var ErrPlusRequired error = plusRequired{}

type plusRequired struct{}

func (plusRequired) Error() string {
	return "This feature is only available in Koel Plus."
}

// ActivationError is why the license service refused to activate or deactivate a key.
type ActivationError struct{ message string }

func (err *ActivationError) Error() string { return err.message }

func Count(ctx context.Context) (int, error) {
	return model.Query[models.License]().Count(ctx)
}

func latest(ctx context.Context) (*models.License, error) {
	license, err := model.Query[models.License]().OrderByDesc("created_at").OrderByDesc("id").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &license, nil
}
