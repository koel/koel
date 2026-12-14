package schema_test

import (
	"path/filepath"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/schema"

	koelconfig "app/config"
	"app/database/migrations"
	dumps "app/database/schema"
)

func openSQLiteFile(t *testing.T, path string) *db.DB {
	t.Helper()

	var cfg config.Config
	koelconfig.Configure(&cfg, config.NewEnv(map[string]string{"DB_CONNECTION": "sqlite", "DB_DATABASE": path}))

	connection, err := db.Open(db.Config{URL: cfg.Database.Connections["sqlite"].URL}, koelconfig.SQLiteDriver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })

	return connection
}

func migrateWithoutCommands(t *testing.T, connection *db.DB) (int, error) {
	t.Helper()
	t.Setenv("PATH", "")

	contents, err := dumps.Dumps.ReadFile("sqlite-schema.sql")
	if err != nil {
		t.Fatal(err)
	}

	migrator := db.Migrator{DB: connection, Migrations: migrations.All, Schema: &db.SchemaDump{Contents: contents}}

	return migrator.Migrate(connection.Context(t.Context()))
}

func TestANewSQLiteFileGetsItsTablesWithoutTheSQLiteCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "koel.sqlite")

	for _, want := range []int{len(migrations.All), 0} {
		ran, err := migrateWithoutCommands(t, openSQLiteFile(t, path))
		if err != nil {
			t.Fatal(err)
		}

		if ran != want {
			t.Errorf("%d migrations ran, want %d", ran, want)
		}
	}
}

func TestAFailedInstallationLeavesNoTablesInSQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "koel.sqlite")
	connection := openSQLiteFile(t, path)
	if err := schema.Create(connection.Context(t.Context()), "hidden_songs", func(table *schema.Blueprint) { table.ID() }); err != nil {
		t.Fatal(err)
	}

	if _, err := migrateWithoutCommands(t, connection); err == nil {
		t.Fatal("the installation should fail")
	}

	tables, err := openSQLiteFile(t, path).Schema().Tables(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(tables) != 1 {
		t.Errorf("the tables are %v", tables)
	}
}
