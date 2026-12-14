package main

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/bootstrap"
	koelconfig "app/config"
	"app/services"
)

func TestMigrationsRunOnATableWithoutIDs(t *testing.T) {
	folder := t.TempDir()
	file := filepath.Join(folder, "koel.sqlite")
	runCommand := func(arguments ...string) {
		t.Helper()

		os.Args = append([]string{"koel"}, arguments...)
		options := bootstrap.Options(services.Files{})
		options.Env = config.NewEnv(map[string]string{
			"APP_BASE_PATH":     folder,
			"APP_KEY":           crypt.GenerateKey(crypt.AES256CBC),
			"DB_CONNECTION":     "sqlite",
			"DB_DATABASE":       file,
			"OTEL_SDK_DISABLED": "true",
		})
		if err := run(options); err != nil {
			t.Fatal(err)
		}
	}
	originalArguments := os.Args
	t.Cleanup(func() { os.Args = originalArguments })
	runCommand("migrate", "--force")

	connection, err := db.Open(db.Config{URL: "sqlite:" + file}, koelconfig.SQLiteDriver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	ctx := connection.Context(t.Context())

	for _, arguments := range [][]string{{"migrate:status"}, {"migrate", "--force"}} {
		if err := schema.Alter(ctx, "migrations", func(table *schema.Blueprint) { table.DropColumn("id") }); err != nil {
			t.Fatal(err)
		}

		runCommand(arguments...)
	}
}
