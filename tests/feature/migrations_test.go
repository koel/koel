package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/migrations"
	"app/tests"
)

func TestADatabaseOfAnOlderPHPKoelIsNotMigrated(t *testing.T) {
	client := tests.New(t)
	if _, err := db.Table("migrations").
		Where("migration", "=", "2026_11_26_200441_add_title_sort_to_songs_table").
		Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("cache").Insert(client.Context(), db.Values{"key": "kept", "value": "1", "expiration": "2030-01-01 00:00:00"}); err != nil {
		t.Fatal(err)
	}

	err := migrations.All[0].Run(client.Context())

	if err == nil {
		t.Fatal("the migration should stop")
	}
	client.AssertDatabaseHas("cache", db.Values{"key": "kept"})
}

func TestEveryTableComparesTextAlike(t *testing.T) {
	client := tests.New(t)
	if dialect := db.From(client.Context()).Dialect(); dialect != db.MySQL && dialect != db.MariaDB {
		t.Skip("only MySQL and MariaDB set a collation per table")
	}

	tables, err := db.Table("information_schema.tables").
		WhereEq("table_schema", db.Raw("database()")).
		WhereEq("table_type", "BASE TABLE").
		WhereNe("table_name", "laraveltest_build").
		WhereNe("table_collation", "utf8mb4_unicode_ci").
		Pluck[string](client.Context(), "table_name")
	if err != nil {
		t.Fatal(err)
	}

	if len(tables) > 0 {
		t.Errorf("these tables compare text by another collation: %v", tables)
	}
}
