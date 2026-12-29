package feature_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/process"
	"go.laravel.com/processtest"
	"go.laravel.com/schema"

	"app/services"
	"app/tests"
)

type installation struct {
	client    *laraveltest.Client
	processes *processtest.Fake
	envPath   string
	restarts  [][]string
}

func newInstallation(t *testing.T, env map[string]string, envFile string) *installation {
	t.Helper()

	directory := t.TempDir()
	env["APP_BASE_PATH"] = directory
	install := &installation{envPath: filepath.Join(directory, ".env")}
	if err := os.WriteFile(install.envPath, []byte(envFile), 0o600); err != nil {
		t.Fatal(err)
	}

	install.client = tests.New(t, laraveltest.Env(env))
	install.processes = processtest.New(install.client)
	services.From(install.client.Context()).RunAgain = func(_ context.Context, withoutVariables []string) error {
		install.restarts = append(install.restarts, withoutVariables)

		return nil
	}

	return install
}

func (install *installation) envFile(t *testing.T) string {
	t.Helper()

	contents, err := os.ReadFile(install.envPath)
	if err != nil {
		t.Fatal(err)
	}

	return string(contents)
}

func (install *installation) ranCount(argument string) int {
	count := 0
	for _, command := range install.processes.Ran() {
		if slices.Contains(command.Args, argument) {
			count++
		}
	}

	return count
}

func TestANewAppKeyRestartsTheInstallationWithoutTheOldOne(t *testing.T) {
	install := newInstallation(t, map[string]string{"APP_KEY": ""}, "APP_KEY=\n")

	install.client.Command("koel:init --no-scheduler").AssertSuccessful()

	if install.ranCount("key:generate") != 1 || install.ranCount("migrate") != 0 {
		t.Fatal("only the key should be set before the restart")
	}
	if len(install.restarts) != 1 || !slices.Equal(install.restarts[0], []string{"APP_KEY"}) {
		t.Fatalf("unexpected restarts %v", install.restarts)
	}
	install.processes.AssertRanWhere(func(command *process.Command) bool {
		return slices.Contains(command.Args, "migrate:status") && slices.Contains(command.UnsetEnv, "APP_KEY")
	})
}

func TestAnAppKeyHiddenByTheEnvironmentIsNotReplaced(t *testing.T) {
	install := newInstallation(t, map[string]string{"APP_KEY": ""}, "APP_KEY=existing\n")

	install.client.Command("koel:init --no-scheduler").AssertExitCode(1)

	if install.ranCount("key:generate") != 0 || len(install.restarts) != 0 {
		t.Fatal("the key in .env should stay")
	}
}

func TestAnUnattendedInstallationFailsWithoutADatabase(t *testing.T) {
	install := newInstallation(t, map[string]string{}, "DB_HOST=db\n")
	install.processes.Respond("*migrate:status*", processtest.Result{ExitCode: 1})

	install.client.Command("koel:init --no-scheduler").AssertExitCode(1)

	if install.envFile(t) != "DB_HOST=db\n" || install.ranCount("migrate") != 0 {
		t.Fatal("nothing should change")
	}
}

func TestNewDatabaseSettingsAreTriedAndRestartTheInstallation(t *testing.T) {
	install := newInstallation(t, map[string]string{}, "DB_CONNECTION=mysql\nDB_HOST=db\n")
	install.processes.Respond("*migrate:status*", processtest.AnswerFunc(func(command *process.Command) processtest.Answer {
		if slices.Contains(command.UnsetEnv, "DB_CONNECTION") {
			return processtest.Result{}
		}

		return processtest.Result{ExitCode: 1}
	}))

	install.client.Command("koel:init --no-scheduler",
		laraveltest.Answer("Do you want to set it up now?", "yes"),
		laraveltest.Answer("Your DB driver of choice", "SQLite"),
		laraveltest.Answer("Path to the DB file", "database/koel.sqlite"),
	).AssertSuccessful()

	if env := install.envFile(t); !strings.Contains(env, "DB_CONNECTION=sqlite-persistent\nDB_HOST=\n") ||
		!strings.Contains(env, "DB_DATABASE=database/koel.sqlite\n") {
		t.Fatalf("unexpected settings:\n%s", env)
	}
	if len(install.restarts) != 1 || !slices.Contains(install.restarts[0], "DB_DATABASE") {
		t.Fatalf("unexpected restarts %v", install.restarts)
	}
}

func (install *installation) useSQLiteFile(path string) {
	database := config.From(install.client.Context()).Database
	database.Connections[database.Default] = config.Connection{URL: "sqlite::memory:?file=sqlite:" + path}
}

func TestSQLiteIsSetUpWithoutQuestions(t *testing.T) {
	install := newInstallation(t, map[string]string{}, "")
	install.useSQLiteFile("database/koel.sqlite")
	folder := filepath.Join(filepath.Dir(install.envPath), "database")

	install.client.Command("koel:init --no-scheduler").AssertSuccessful().
		AssertErrorOutputContains(filepath.Join(folder, "koel.sqlite")).AssertErrorOutputContains("serve`")

	info, err := os.Stat(folder)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Errorf("the database's folder has the permissions %s", info.Mode())
	}
}

func TestANewSQLiteFileIsForItsOwnerOnly(t *testing.T) {
	install := newInstallation(t, map[string]string{}, "")
	path := filepath.Join(t.TempDir(), "koel.sqlite")
	install.useSQLiteFile(path)

	install.client.Command("koel:init --no-scheduler").AssertSuccessful()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("the database has the permissions %s", info.Mode())
	}
}

func TestAnUnusableSQLiteFileStopsTheInstallation(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	for path, message := range map[string]string{
		filepath.Join(t.TempDir(), "unmounted", "koel.sqlite"): "does not exist",
		t.TempDir(): "is a folder",
		executable:  "is the koel program",
	} {
		install := newInstallation(t, map[string]string{}, "")
		install.useSQLiteFile(path)

		install.client.Command("koel:init --no-scheduler").AssertExitCode(1).AssertErrorOutputContains(message)

		if install.ranCount("migrate") != 0 {
			t.Errorf("Koel was installed on %s", path)
		}
	}
}

func TestTheDefaultAdminIsCreatedOnce(t *testing.T) {
	install := newInstallation(t, map[string]string{}, "")

	install.client.Command("koel:init --no-scheduler").AssertSuccessful().AssertErrorOutputContains("admin@koel.dev")
	install.client.Command("koel:init --no-scheduler").AssertSuccessful().AssertErrorOutputMissing("admin@koel.dev")

	install.client.AssertDatabaseCount("users", 1)
}

func TestANewInstallationStartsWithTheExampleSettings(t *testing.T) {
	install := newInstallation(t, map[string]string{}, "")
	if err := os.Remove(install.envPath); err != nil {
		t.Fatal(err)
	}

	install.client.Command("koel:init --no-scheduler").AssertSuccessful()

	if install.envFile(t) != "APP_NAME=Koel\nAPP_KEY=\n" || len(install.restarts) != 1 || install.ranCount("migrate") != 0 {
		t.Fatalf("restarted %d times with the settings %q", len(install.restarts), install.envFile(t))
	}
}

func TestANewInstallationKeepsTheDatabaseOfItsEnvironment(t *testing.T) {
	for given, expected := range map[string]string{"pgsql": "pgsql", "": "mysql"} {
		t.Setenv("DB_CONNECTION", given)
		t.Setenv("DB_HOST", "db.local")
		install := newInstallation(t, map[string]string{}, "")
		if err := os.Remove(install.envPath); err != nil {
			t.Fatal(err)
		}

		install.client.Command("koel:init --no-scheduler").AssertSuccessful()

		if env := install.envFile(t); !strings.Contains(env, "DB_CONNECTION="+expected+"\nDB_HOST=db.local\n") {
			t.Errorf("unexpected settings for DB_CONNECTION=%q:\n%s", given, env)
		}
	}
}

func TestANewInstallationIgnoresUnsetDatabaseSettingsOfItsEnvironment(t *testing.T) {
	t.Setenv("DB_HOST", "null")
	install := newInstallation(t, map[string]string{}, "")
	if err := os.Remove(install.envPath); err != nil {
		t.Fatal(err)
	}

	install.client.Command("koel:init --no-scheduler").AssertSuccessful()

	if env := install.envFile(t); env != "APP_NAME=Koel\nAPP_KEY=\n" {
		t.Fatalf("unexpected settings:\n%s", env)
	}
}

func TestAnUpgradeTellsOpenTabsOfTheNewBuild(t *testing.T) {
	install := newInstallation(t, map[string]string{"BROADCAST_CONNECTION": "sse"}, "")

	install.client.Command("koel:init --no-scheduler").AssertSuccessful()

	if events := tests.EventsNamed(t, install.client, "app.updated"); len(events) != 1 {
		t.Errorf("open tabs hear %d times of the update", len(events))
	}
}

func TestInitRefusesAPHPKoelDatabase(t *testing.T) {
	install := newInstallation(t, map[string]string{}, "")
	if _, err := db.Table("migrations").Where("migration", "=", "2026_12_06_000001_rebuild_cache_table").
		Delete(install.client.Context()); err != nil {
		t.Fatal(err)
	}

	install.client.Command("koel:init --no-scheduler").AssertExitCode(1).AssertErrorOutputContains("koel:migrate-go")

	if install.ranCount("migrate") != 0 {
		t.Fatal("the database should stay as it is")
	}
}

func TestInitInstallsOnAnEmptyDatabase(t *testing.T) {
	install := newInstallation(t, map[string]string{}, "")
	if dialect := db.From(install.client.Context()).Dialect(); dialect == db.MySQL || dialect == db.MariaDB {
		t.Skip("MySQL and MariaDB can't roll back a dropped table")
	}
	if err := schema.Drop(install.client.Context(), "migrations"); err != nil {
		t.Fatal(err)
	}

	install.client.Command("koel:init --no-scheduler").AssertSuccessful()

	if install.ranCount("migrate") != 1 {
		t.Fatal("the database should be migrated")
	}
}
