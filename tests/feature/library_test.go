package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/enums"
	"app/jobs"
	"app/models"
	"app/services/library"
	"app/services/scanning"
	"app/tests"
)

func fixturesPath(t *testing.T, subPath string) string {
	t.Helper()

	path, err := filepath.Abs(filepath.Join("testdata", subPath))
	if err != nil {
		t.Fatal(err)
	}

	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}

	return real
}

func mediaFile(t *testing.T, subPath string) string {
	return filepath.Join(fixturesPath(t, "songs"), subPath)
}

func admin(client *laraveltest.Client) models.User {
	return client.Create(factories.UserWithRole(enums.RoleAdmin))
}

func scanConfig(owner models.User) library.ScanConfiguration {
	return library.ScanConfiguration{Owner: owner, MakesPublic: true, ExtractsFolderStructure: true}
}

func forced(config library.ScanConfiguration, ignores ...enums.ScanTag) library.ScanConfiguration {
	config.Force = true
	config.Ignores = ignores

	return config
}

func scanFolder(t *testing.T, client *laraveltest.Client, folder string, config library.ScanConfiguration, jobs int) scanning.ScanSummary {
	t.Helper()

	ctx := client.Context()
	if _, err := library.UpdateMediaPath(ctx, folder); err != nil {
		t.Fatal(err)
	}

	files, err := scanning.GatherFiles(ctx, folder)
	if err != nil {
		t.Fatal(err)
	}

	summary, err := scanning.Scan(ctx, files, config, jobs, func(scanning.ScanResult) {})
	if err != nil {
		t.Fatal(err)
	}

	return summary
}

func scanFixtures(t *testing.T, client *laraveltest.Client, config library.ScanConfiguration) scanning.ScanSummary {
	return scanFolder(t, client, fixturesPath(t, "songs"), config, 1)
}

func newLibraryClient(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	client := tests.New(t, append([]laraveltest.Option{laraveltest.FakeDisk("images")}, with...)...)
	queuetest.New(client, queuetest.Only(jobs.PruneLibrary{}))

	return client
}

func songAt(t *testing.T, client *laraveltest.Client, path string) *models.Song {
	t.Helper()

	song, err := model.Query[models.Song]().WhereEq("path", path).With("artist", "album.artist", "genres").First(client.Context())
	if err != nil {
		return nil
	}

	return &song
}

func firstSong(t *testing.T, client *laraveltest.Client) models.Song {
	t.Helper()

	song, err := model.Query[models.Song]().OrderBy("path").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return song
}

func copyFile(t *testing.T, source, destination string) {
	t.Helper()

	contents, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(destination, contents, 0o644); err != nil {
		t.Fatal(err)
	}
}
