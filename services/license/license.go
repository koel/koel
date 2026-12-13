// Package license tells whether the install runs Koel Plus.
package license

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/model"

	"app/models"
)

const (
	StatusCacheKey = "license-status"
	StatusValid    = "valid"
)

type Service interface {
	IsPlus(ctx context.Context) (bool, error)
}

// Stored reads the status that the last check of the stored license left in the cache. Without a license, or with
// no status cached, the install runs the community edition.
type Stored struct{}

func (Stored) IsPlus(ctx context.Context) (bool, error) {
	hasLicense, err := model.Query[models.License]().Exists(ctx)
	if !hasLicense || err != nil {
		return false, err
	}

	status, _, err := cache.Get[string](ctx, StatusCacheKey)

	return status == StatusValid, err
}

var ErrPlusRequired error = plusRequired{}

type plusRequired struct{}

func (plusRequired) Error() string {
	return "This feature is only available in Koel Plus."
}
