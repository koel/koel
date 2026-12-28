package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

const firstGoMigration = "2026_12_06_000001_rebuild_cache_table"

// IsPHPKoelDatabase is true for a database that PHP Koel set up and Koel hasn't migrated yet.
func IsPHPKoelDatabase(ctx context.Context) (bool, error) {
	hasMigrations, err := schema.HasTable(ctx, "migrations")
	if err != nil || !hasMigrations {
		return false, err
	}

	hasMoved, err := db.Table("migrations").Where("migration", "=", firstGoMigration).Exists(ctx)

	return !hasMoved, err
}
