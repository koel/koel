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

// Service is what the install is licensed for. An app running Koel that doesn't let admins activate a license
// returns an error with a 404 status from Activate.
type Service interface {
	IsPlus(ctx context.Context) (bool, error)
	Status(ctx context.Context) (Status, error)
	Activate(ctx context.Context, key string) (models.License, error)
	Deactivate(ctx context.Context, license models.License) error
}

// Stored follows the status of the license activated with Koel's license service.
type Stored struct{}

func (Stored) IsPlus(ctx context.Context) (bool, error) {
	status, err := CurrentStatus(ctx)

	return status.Kind == enums.LicenseValid, err
}

func (Stored) Status(ctx context.Context) (Status, error) {
	return CurrentStatus(ctx)
}

func (Stored) Activate(ctx context.Context, key string) (models.License, error) {
	return Activate(ctx, key)
}

func (Stored) Deactivate(ctx context.Context, license models.License) error {
	return Deactivate(ctx, license)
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
