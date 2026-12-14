package feature_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/services/library"
	"app/tests"
)

func TestPruneRemovesOnlyWhatNoSongUses(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	song := client.Create(factories.Song)
	album := client.Create(factories.Album)
	artist := client.Create(factories.Artist)
	genre := client.Create(factories.Genre)
	client.Travel(2 * time.Minute)
	newAlbum := client.Create(factories.Album)

	client.Command("koel:prune --dry-run").
		AssertSuccessful().
		AssertErrorOutputContains("Dry run: no changes made.").
		AssertOutputContains("(ID: " + album.ID + ")").
		AssertOutputContains("(ID: " + artist.ID + ")").
		AssertOutputContains("(ID: " + genre.PublicID + ")")
	client.AssertModelExists(&album).AssertModelExists(&artist).AssertModelExists(&genre)

	client.Command("koel:prune").AssertSuccessful()

	client.AssertModelMissing(&album).AssertModelMissing(&artist).AssertModelMissing(&genre)
	client.AssertModelExists(&song).AssertModelExists(&newAlbum).AssertDatabaseHas("albums", db.Values{"id": *song.AlbumID})
}

func TestOnlyOldTemporaryFilesAreRemoved(t *testing.T) {
	artifacts := tempFolder(t)
	client := tests.New(t, laraveltest.Env(map[string]string{"ARTIFACTS_PATH": artifacts}))
	recent := filepath.Join(artifacts, "tmp", "recent")
	old := filepath.Join(artifacts, "tmp", "nested", "old")
	outside := filepath.Join(artifacts, "transcodes", "old.m4a")

	for _, path := range []string{recent, old, outside} {
		copyFile(t, mediaFile(t, "blank.mp3"), path)
	}
	twoHoursAgo := time.Now().Add(-2 * time.Hour)
	for _, path := range []string{old, outside} {
		if err := os.Chtimes(path, twoHoursAgo, twoHoursAgo); err != nil {
			t.Fatal(err)
		}
	}

	client.Command("koel:clean-up-temp-files --age=60").AssertSuccessful()

	assertIDs(t, filesUnder(t, artifacts), "tmp/recent", "transcodes/old.m4a")
}

func TestSmallCoversAreGeneratedForAlbumsWithoutOne(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	album := client.Create(factories.Album)
	missing := client.Create(factories.Album, func(album *models.Album) { album.Cover = new("missing.webp") })
	cover, err := os.ReadFile(filepath.Join("testdata", "cover.png"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := library.StoreAlbumCover(client.Context(), &album, cover); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.Album]().WhereEq("id", album.ID).Update(client.Context(), db.Values{"small_cover": nil}); err != nil {
		t.Fatal(err)
	}

	client.Command("koel:generate-small-covers").AssertSuccessful()

	client.AssertDatabaseMissing("albums", db.Values{"id": album.ID, "small_cover": nil})
	client.AssertDatabaseHas("albums", db.Values{"id": missing.ID, "small_cover": nil})
}

func TestMissingFileSizesAreFilled(t *testing.T) {
	client := tests.New(t)
	path := mediaFile(t, "blank.mp3")
	sizeless := func(path string, storage *enums.SongStorageType) func(*models.Song) {
		return func(song *models.Song) { song.Path, song.Storage, song.FileSize = path, storage, nil }
	}
	found := client.Create(factories.Song, sizeless(path, nil))
	client.Create(factories.Song, sizeless("/no/such/file.mp3", nil))
	client.Create(factories.Song, sizeless("s3://bucket/file.mp3", new(enums.S3Storage)))
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	client.Command("koel:fill-file-sizes").
		AssertSuccessful().
		AssertOutputContains("File not found                    ┆ 1").
		AssertOutputContains("Skipped (storage needs Koel Plus) ┆ 1")

	client.AssertDatabaseHas("songs", db.Values{"id": found.ID, "file_size": info.Size()})
	client.AssertDatabaseHas("songs", db.Values{"path": "/no/such/file.mp3", "file_size": nil})
}
