package license

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
)

const (
	statusCacheKey = "license-status"

	settledStatusLifetime = 7 * 24 * time.Hour
	unknownStatusLifetime = 15 * time.Minute
	gracePeriod           = 30 * 24 * time.Hour
)

// Status is how the license stands. License is nil without one.
type Status struct {
	Kind    enums.LicenseStatus
	License *models.License
}

// resolvedStatus keeps the status within a request, a command or a job.
var resolvedStatus = laravel.Once(func(context.Context) (*atomic.Pointer[Status], error) {
	return new(atomic.Pointer[Status]), nil
})

func forgetResolvedStatus(ctx context.Context) error {
	resolved, err := resolvedStatus(ctx)
	if err != nil {
		return err
	}
	resolved.Store(nil)

	return nil
}

// CurrentStatus is the status last cached, or else the license service's answer.
func CurrentStatus(ctx context.Context) (Status, error) {
	resolved, err := resolvedStatus(ctx)
	if err != nil {
		return Status{}, err
	}

	if status := resolved.Load(); status != nil {
		return *status, nil
	}

	status, err := cachedOrFreshStatus(ctx)
	if err != nil {
		return Status{}, err
	}

	if status.Kind != enums.LicenseUnknown {
		resolved.Store(&status)
	}

	return status, nil
}

func cachedOrFreshStatus(ctx context.Context) (Status, error) {
	license, err := latest(ctx)
	if license == nil || err != nil {
		return Status{Kind: enums.NoLicense}, err
	}

	cached, _, err := cache.Get[string](ctx, statusCacheKey)
	if err == nil {
		switch kind := enums.LicenseStatus(cached); kind {
		case enums.LicenseValid, enums.LicenseInvalid, enums.LicenseUnknown:
			return Status{Kind: kind, License: license}, nil
		}
	}

	return validate(ctx, *license)
}

// FreshStatus asks the license service whatever the cache says.
func FreshStatus(ctx context.Context) (Status, error) {
	return FreshStatusOf(ctx, Stored{})
}

// FreshStatusOf forgets the cached status before asking the service, so Stored asks the license service.
func FreshStatusOf(ctx context.Context, service Service) (Status, error) {
	if err := cache.Forget(ctx, statusCacheKey); err != nil {
		return Status{}, err
	}

	if err := forgetResolvedStatus(ctx); err != nil {
		return Status{}, err
	}

	return service.Status(ctx)
}

// validate finishes even when the visitor leaves, or an abandoned request would turn Koel Plus off for a while.
func validate(ctx context.Context, license models.License) (Status, error) {
	ctx = context.WithoutCancel(ctx)

	key, err := decryptKey(ctx, license.Key)
	if err != nil {
		return settle(ctx, enums.LicenseInvalid, license)
	}

	response, err := post(ctx, "validate", formOf(key, license))
	if err != nil {
		slog.ErrorContext(ctx, "The license service can't be reached.", "error", err)

		return settleUnknown(ctx, license)
	}

	if response.Status == http.StatusBadRequest || response.Status == http.StatusNotFound {
		if err := model.Update(ctx, &license, db.Values{"last_validated_at": nil}); err != nil {
			return Status{}, err
		}

		return settle(ctx, enums.LicenseInvalid, license)
	}

	if response.Failed() {
		slog.ErrorContext(ctx, "The license service failed to validate the license.", "status", response.Status)

		return settleUnknown(ctx, license)
	}

	body, err := readAnswer(response)
	if err != nil {
		slog.ErrorContext(ctx, "The license service's answer can't be read.")

		return Status{Kind: unknownKind(ctx, license), License: &license}, nil
	}

	saved, err := save(ctx, body)
	if err != nil {
		return Status{}, err
	}

	return settle(ctx, enums.LicenseValid, saved)
}

func settle(ctx context.Context, kind enums.LicenseStatus, license models.License) (Status, error) {
	return cacheStatus(ctx, kind, license, settledStatusLifetime)
}

// settleUnknown caches the status briefly, as the service is expected back soon.
func settleUnknown(ctx context.Context, license models.License) (Status, error) {
	return cacheStatus(ctx, unknownKind(ctx, license), license, unknownStatusLifetime)
}

// unknownKind keeps Koel Plus for a while after the service last confirmed the license.
func unknownKind(ctx context.Context, license models.License) enums.LicenseStatus {
	if license.LastValidatedAt != nil && date.Now(ctx).Sub(*license.LastValidatedAt) < gracePeriod {
		return enums.LicenseValid
	}

	return enums.LicenseUnknown
}

func cacheStatus(ctx context.Context, kind enums.LicenseStatus, license models.License, lifetime time.Duration) (Status, error) {
	if err := cache.Put(ctx, statusCacheKey, string(kind), lifetime); err != nil {
		return Status{}, err
	}

	return Status{Kind: kind, License: &license}, forgetResolvedStatus(ctx)
}
