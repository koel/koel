package feature_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/process"
	"go.laravel.com/processtest"
	"go.laravel.com/storage"
)

func newMove(t *testing.T, env map[string]string, failing ...string) *checkup {
	t.Helper()

	move := newCheckup(t, env)
	for _, command := range []string{"migrate --force", "search:index", "koel:search:import"} {
		answer := processtest.Result{}
		if slices.Contains(failing, command) {
			answer.ExitCode = 1
		}
		move.processes.Respond("* "+command, answer)
	}

	return move
}

func (move *checkup) ran(command string) bool {
	return slices.ContainsFunc(move.processes.Ran(), func(ran *process.Command) bool {
		return strings.HasSuffix(ran.String(), " "+command)
	})
}

func TestTheMoveSwapsPHPKoelsCronLineForKoels(t *testing.T) {
	move := newMove(t, nil)
	directory := config.From(move.client.Context()).App.BasePath
	crontab := "0 1 * * * backup\n* * * * * cd " + directory + " && php artisan schedule:run\n"
	move.crontab = processtest.AnswerFunc(func(command *process.Command) processtest.Answer {
		if slices.Contains(command.Args, "-") {
			crontab = command.Input
		}

		return processtest.Result{Output: crontab}
	})

	move.client.Command("koel:migrate-go").AssertSuccessful()

	if !strings.HasPrefix(crontab, "0 1 * * * backup\n* * * * * cd ") || strings.Contains(crontab, "artisan") ||
		!strings.Contains(crontab, " schedule:run") {
		t.Fatalf("unexpected crontab:\n%s", crontab)
	}
}

func TestTheMoveGoesOnWithoutACrontab(t *testing.T) {
	move := newMove(t, nil)
	move.crontab = processtest.Result{ExitCode: 1, ErrorOutput: "crontab: permission denied"}

	move.client.Command("koel:migrate-go").AssertSuccessful().AssertErrorOutputContains("schedule:run")

	if !move.ran("migrate --force") {
		t.Fatal("the database should be migrated")
	}
}

func TestTheMoveStopsWhenTheDatabaseFailsToMigrate(t *testing.T) {
	move := newMove(t, map[string]string{"SEARCH_ENGINE": "meilisearch"}, "migrate --force")

	move.client.Command("koel:migrate-go").AssertExitCode(1)

	if move.ran("search:index") || move.ran("whoami") {
		t.Fatal("nothing should run after the failed migration")
	}
	move.processes.AssertNotRan("crontab -l")
}

func TestTheMoveBuildsTheIndexOfAnExternalSearchEngine(t *testing.T) {
	for engine, builds := range map[string]bool{"meilisearch": true, "algolia": true, "bleve": false, "database": false} {
		move := newMove(t, map[string]string{"SEARCH_ENGINE": engine})

		move.client.Command("koel:migrate-go").AssertSuccessful()

		if move.ran("search:index") != builds || move.ran("koel:search:import") != builds {
			t.Errorf("%s: building the index is %t", engine, !builds)
		}
	}
}

func TestTheMoveGoesOnWhenTheSearchIndexFails(t *testing.T) {
	move := newMove(t, map[string]string{"SEARCH_ENGINE": "meilisearch"}, "search:index")

	move.client.Command("koel:migrate-go").
		AssertSuccessful().
		AssertErrorOutputContains("koel:search:import").
		AssertErrorOutputContains("Checking Koel setup")

	if move.ran("koel:search:import") {
		t.Fatal("the import needs the index")
	}
}

func writePublicFile(t *testing.T, client *laraveltest.Client, name, contents string) string {
	t.Helper()

	path := filepath.Join(config.From(client.Context()).App.BasePath, "public", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestTheMoveMovesOldImagesAndRemovesOldManifests(t *testing.T) {
	move := newMove(t, nil)
	disk := storage.Use("images")
	if err := disk.Put(move.client.Context(), "known.webp", []byte("new")); err != nil {
		t.Fatal(err)
	}
	writePublicFile(t, move.client, "img/storage/known.webp", "old")
	writePublicFile(t, move.client, "img/storage/nested/cover.webp", "cover")
	untouched := writePublicFile(t, move.client, "manifest.json", `{"start_url": "https://your.koel.host/"}`)
	edited := writePublicFile(t, move.client, "manifest-remote.json", `{"start_url": "https://music.example.com/remote"}`)

	move.client.Command("koel:migrate-go").AssertSuccessful()

	for name, want := range map[string]string{"known.webp": "new", "nested/cover.webp": "cover"} {
		if contents, err := disk.Get(move.client.Context(), name); err != nil || string(contents) != want {
			t.Errorf("%s holds %q: %v", name, contents, err)
		}
	}
	for path, stays := range map[string]bool{filepath.Join(filepath.Dir(untouched), "img/storage"): false, untouched: false, edited: true} {
		if _, err := os.Stat(path); (err == nil) != stays {
			t.Errorf("%s: %v", path, err)
		}
	}
}

func TestTheMoveFollowsLinksToOldImages(t *testing.T) {
	move := newMove(t, nil)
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
	link := filepath.Join(filepath.Dir(writePublicFile(t, move.client, "img/other.txt", "")), "storage")
	if err := errors.Join(
		os.Symlink(filepath.Join(otherDisk, "folder"), link),
		os.Symlink(filepath.Join(otherDisk, "single.webp"), filepath.Join(otherDisk, "folder", "linked.webp")),
	); err != nil {
		t.Fatal(err)
	}

	move.client.Command("koel:migrate-go").AssertSuccessful()

	disk := storage.Use("images")
	for name, want := range map[string]string{"cover.webp": "cover", "linked.webp": "single"} {
		if contents, err := disk.Get(move.client.Context(), name); err != nil || string(contents) != want {
			t.Errorf("%s holds %q: %v", name, contents, err)
		}
	}
	if _, err := os.Stat(filepath.Join(link, ".gitignore")); err != nil {
		t.Errorf("what isn't an image should stay: %v", err)
	}
}

func TestImagesStayInTheOldFolderWhenItIsStillInUse(t *testing.T) {
	move := newMove(t, map[string]string{"IMAGE_STORAGE_DIR": "img/storage"})
	image := writePublicFile(t, move.client, "img/storage/cover.webp", "cover")

	move.client.Command("koel:migrate-go").AssertSuccessful()

	if _, err := os.Stat(image); err != nil {
		t.Fatal(err)
	}
}
