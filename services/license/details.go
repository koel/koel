package license

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var errNotSerializedText = errors.New("license: the key isn't a string PHP serialized")

// Details are what Settings shows of the stored license.
type Details struct {
	ShortKey      *string
	CustomerName  *string
	CustomerEmail *string
}

// StoredDetails are all nil without a license.
func StoredDetails(ctx context.Context) (Details, error) {
	license, err := model.Query[models.License]().OrderByDesc("created_at").First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			err = nil
		}

		return Details{}, err
	}

	var details Details
	if key, err := decryptKey(ctx, license.Key); err == nil {
		details.ShortKey = new("****-" + key[strings.LastIndex(key, "-")+1:])
	}

	if license.Meta != nil {
		details.CustomerName = &license.Meta.V.CustomerName
		details.CustomerEmail = &license.Meta.V.CustomerEmail
	}

	return details, nil
}

// decryptKey undoes PHP's Crypt::encrypt, which serializes the text first, as in s:3:"key";.
func decryptKey(ctx context.Context, encrypted string) (string, error) {
	serialized, err := crypt.DecryptString(ctx, encrypted)
	if err != nil {
		return "", err
	}

	_, text, hasPrefix := strings.Cut(serialized, `:"`)
	text, hasSuffix := strings.CutSuffix(text, `";`)
	if !strings.HasPrefix(serialized, "s:") || !hasPrefix || !hasSuffix {
		return "", errNotSerializedText
	}

	return text, nil
}
