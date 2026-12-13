package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func storeCacheExpirationsAsDatetimes(ctx context.Context) error {
	for _, table := range []string{"cache", "encyclopedia_cache"} {
		if err := recreateCacheTable(ctx, table, (*schema.Blueprint).DateTime); err != nil {
			return err
		}
	}

	return recreateCacheLocksTable(ctx, (*schema.Blueprint).DateTime)
}
