package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func rebuildCacheTable(ctx context.Context) error {
	return recreateCacheTable(ctx, "cache", (*schema.Blueprint).Timestamp)
}

func recreateCacheTable(ctx context.Context, name string, expiration func(table *schema.Blueprint, name string) *db.Column) error {
	if err := schema.DropIfExists(ctx, name); err != nil {
		return err
	}

	return schema.Create(ctx, name, func(table *schema.Blueprint) {
		table.String("key").Primary()
		table.MediumText("value")
		expiration(table, "expiration").Index()
	})
}
