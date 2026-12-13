package license

import (
	"context"
	"net/http"
	"net/url"

	"go.laravel.com/cache"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
)

// Activate finishes even when the visitor leaves, as the service counts each activation.
func Activate(ctx context.Context, key string) (models.License, error) {
	ctx = context.WithoutCancel(ctx)

	response, err := post(ctx, "activate", url.Values{"license_key": {key}, "instance_name": {instanceName}})
	if err != nil {
		return models.License{}, err
	}

	if response.Failed() {
		return models.License{}, refusal(response)
	}

	body, err := readAnswer(response)
	if err != nil {
		return models.License{}, err
	}

	if body.storeID != storeID {
		return models.License{}, &ActivationError{"This license key is not from Koel’s official store."}
	}

	license, err := save(ctx, body)
	if err != nil {
		return models.License{}, err
	}

	_, err = settle(ctx, enums.LicenseValid, license)

	return license, err
}

// Deactivate also deletes a license the service no longer knows, left over from a failed activation.
func Deactivate(ctx context.Context, license models.License) error {
	key, err := decryptKey(ctx, license.Key)
	if err != nil {
		return err
	}

	response, err := post(ctx, "deactivate", formOf(key, license))
	if err != nil {
		return err
	}

	if response.Status == http.StatusNotFound {
		return remove(ctx, license)
	}

	if response.Failed() {
		return refusal(response)
	}

	body, err := response.JSON[struct {
		Deactivated bool `json:"deactivated"`
	}]()
	if err != nil {
		return err
	}

	if !body.Deactivated {
		return &ActivationError{"The license service didn’t deactivate the license."}
	}

	return remove(ctx, license)
}

func remove(ctx context.Context, license models.License) error {
	if err := model.Delete(ctx, &license); err != nil {
		return err
	}

	if err := cache.Forget(ctx, statusCacheKey); err != nil {
		return err
	}

	return forgetResolvedStatus(ctx)
}
