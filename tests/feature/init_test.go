package feature_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/process"
	"go.laravel.com/processtest"
	"go.laravel.com/storage"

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
		laraveltest.Answer("Absolute path to the DB file", "/koel/koel.sqlite"),
	).AssertSuccessful()

	if env := install.envFile(t); !strings.Contains(env, "DB_CONNECTION=sqlite-persistent\nDB_HOST=\n") ||
		!strings.Contains(env, "DB_DATABASE=/koel/koel.sqlite\n") {
		t.Fatalf("unexpected settings:\n%s", env)
	}
	if len(install.restarts) != 1 || !slices.Contains(install.restarts[0], "DB_DATABASE") {
		t.Fatalf("unexpected restarts %v", install.restarts)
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

func (install *installation) writePublicFile(t *testing.T, name, contents string) string {
	t.Helper()

	path := filepath.Join(filepath.Dir(install.envPath), "public", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestAnUpgradeMovesOldImagesAndRemovesOldManifests(t *testing.T) {
	install := newInstallation(t, map[string]string{"BROADCAST_CONNECTION": "sse"}, "")
	disk := storage.Use("images")
	if err := disk.Put(install.client.Context(), "known.webp", []byte("new")); err != nil {
		t.Fatal(err)
	}
	install.writePublicFile(t, "img/storage/known.webp", "old")
	install.writePublicFile(t, "img/storage/nested/cover.webp", "cover")
	untouched := install.writePublicFile(t, "manifest.json", `{"start_url": "https://your.koel.host/"}`)
	edited := install.writePublicFile(t, "manifest-remote.json", `{"start_url": "https://music.example.com/remote"}`)

	install.client.Command("koel:init --no-scheduler").AssertSuccessful()

	for name, want := range map[string]string{"known.webp": "new", "nested/cover.webp": "cover"} {
		if contents, err := disk.Get(install.client.Context(), name); err != nil || string(contents) != want {
			t.Errorf("%s holds %q: %v", name, contents, err)
		}
	}
	for path, stays := range map[string]bool{filepath.Join(filepath.Dir(untouched), "img/storage"): false, untouched: false, edited: true} {
		if _, err := os.Stat(path); (err == nil) != stays {
			t.Errorf("%s: %v", path, err)
		}
	}
	if events := tests.EventsNamed(t, install.client, "app.updated"); len(events) != 1 {
		t.Errorf("open tabs hear %d times of the update", len(events))
	}
}

func TestAnUpgradeFollowsLinksToOldImages(t *testing.T) {
	install := newInstallation(t, map[string]string{}, "")
	otherDisk := t.TempDir()
	for name, contents := range map[string]string{"folder/cover.webp": "cover", "folder/.gitignore": "*", "single.webp": "single"} {
		path := filepath.Join(otherDisk, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(filepath.Dir(install.writePublicFile(t, "img/other.txt", "")), "storage")
	if err := errors.Join(
		os.Symlink(filepath.Join(otherDisk, "folder"), link),
		os.Symlink(filepath.Join(otherDisk, "single.webp"), filepath.Join(otherDisk, "folder", "linked.webp")),
	); err != nil {
		t.Fatal(err)
	}

	install.client.Command("koel:init --no-scheduler").AssertSuccessful()

	disk := storage.Use("images")
	for name, want := range map[string]string{"cover.webp": "cover", "linked.webp": "single"} {
		if contents, err := disk.Get(install.client.Context(), name); err != nil || string(contents) != want {
			t.Errorf("%s holds %q: %v", name, contents, err)
		}
	}
	if _, err := os.Stat(filepath.Join(link, ".gitignore")); err != nil {
		t.Errorf("what isn't an image should stay: %v", err)
	}
}

func TestImagesStayInTheOldFolderWhenItIsStillInUse(t *testing.T) {
	install := newInstallation(t, map[string]string{"IMAGE_STORAGE_DIR": "img/storage"}, "")
	image := install.writePublicFile(t, "img/storage/cover.webp", "cover")

	install.client.Command("koel:init --no-scheduler").AssertSuccessful()

	if _, err := os.Stat(image); err != nil {
		t.Fatal(err)
	}
}
