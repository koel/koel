package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func rebuildCacheLocksTable(ctx context.Context) error {
	return recreateCacheLocksTable(ctx, (*schema.Blueprint).Timestamp)
}

func recreateCacheLocksTable(ctx context.Context, expiration func(table *schema.Blueprint, name string) *db.Column) error {
	if err := schema.DropIfExists(ctx, "cache_locks"); err != nil {
		return err
	}

	return schema.Create(ctx, "cache_locks", func(table *schema.Blueprint) {
		table.String("key").Primary()
		table.String("owner")
		expiration(table, "expiration").Index()
	})
}
