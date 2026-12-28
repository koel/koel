package license

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/url"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
	"app/values"
)

const (
	apiURL       = "https://licenses.koel.dev/v1/licenses/"
	storeID      = 62_685
	instanceName = "Koel Plus"
)

var errNotLicense = errors.New("license: the service answered without a license")

// answer is the license service's answer about a key it knows.
type answer struct {
	LicenseKey struct {
		Key       string  `json:"key"`
		CreatedAt string  `json:"created_at"`
		ExpiresAt *string `json:"expires_at"`
	} `json:"license_key"`
	Instance values.LicenseInstance `json:"instance"`
	Meta     jsontext.Value         `json:"meta"`

	storeID  int64
	customer values.LicenseMeta
}

func readAnswer(response *httpclient.Response) (answer, error) {
	body, err := response.JSON[answer]()
	if err != nil {
		return answer{}, err
	}

	if body.LicenseKey.Key == "" {
		return answer{}, errNotLicense
	}

	var store struct {
		ID int64 `json:"store_id"`
	}
	if err := json.Unmarshal(body.Meta, &store); err != nil {
		return answer{}, err
	}
	body.storeID = store.ID

	return body, json.Unmarshal(body.Meta, &body.customer)
}

func post(ctx context.Context, action string, form url.Values) (*httpclient.Response, error) {
	return httpclient.AcceptJSON().Form(form).Post(ctx, apiURL+action)
}

func formOf(key string, license models.License) url.Values {
	form := url.Values{"license_key": {key}, "instance_id": {""}}
	if license.Instance != nil {
		form.Set("instance_id", license.Instance.V.ID)
	}

	return form
}

func refusal(response *httpclient.Response) error {
	body, err := response.JSON[struct {
		Error string `json:"error"`
	}]()
	if err != nil || body.Error == "" {
		return &ActivationError{fmt.Sprintf("The license service answered with %d.", response.Status)}
	}

	return &ActivationError{body.Error}
}

func save(ctx context.Context, body answer) (models.License, error) {
	encryptedKey, err := encryptKey(ctx, body.LicenseKey.Key)
	if err != nil {
		return models.License{}, err
	}

	changes := map[string]any{
		"key":               encryptedKey,
		"instance":          &values.Lenient[values.LicenseInstance]{V: body.Instance},
		"meta":              &values.Lenient[values.LicenseMeta]{V: body.customer},
		"expires_at":        nil,
		"last_validated_at": date.Now(ctx),
	}

	if createdAt, ok := values.ParseAPITimestamp(body.LicenseKey.CreatedAt); ok {
		changes["created_at"] = createdAt
	}

	if body.LicenseKey.ExpiresAt != nil {
		if expiresAt, ok := values.ParseAPITimestamp(*body.LicenseKey.ExpiresAt); ok {
			changes["expires_at"] = expiresAt
		}
	}

	license, _, err := model.UpdateOrCreate[models.License](ctx,
		map[string]any{"hash": hashOfKey(ctx, body.LicenseKey.Key)},
		changes,
	)

	return license, err
}
