package license

import (
	"context"
	"strings"

	"app/models"
)

// Details are what Settings shows of the stored license.
type Details struct {
	ShortKey      *string
	CustomerName  *string
	CustomerEmail *string
}

// StoredDetails are all nil without a license.
func StoredDetails(ctx context.Context) (Details, error) {
	license, err := latest(ctx)
	if license == nil || err != nil {
		return Details{}, err
	}

	return DetailsOf(ctx, *license), nil
}

func DetailsOf(ctx context.Context, license models.License) Details {
	var details Details
	if key, err := decryptKey(ctx, license.Key); err == nil {
		details.ShortKey = new("****-" + key[strings.LastIndex(key, "-")+1:])
	}

	if license.Meta != nil {
		details.CustomerName = &license.Meta.V.CustomerName
		details.CustomerEmail = &license.Meta.V.CustomerEmail
	}

	return details
}
