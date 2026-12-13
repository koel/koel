package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestScanningAFolderAddsItsSongs(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	client.Create(factories.User)

	client.Command("scan testdata/songs").
		AssertSuccessful().
		AssertErrorOutputContains("9 added, 0 updated, 0 unchanged, 1 failed")

	client.AssertDatabaseCount("songs", 9)
	client.AssertDatabaseCount("artists", 3)
	client.AssertDatabaseHas("artists", db.Values{"name": "Koel"})
	client.AssertDatabaseHas("albums", db.Values{"name": "Koel Testing Vol. 1", "artist_name": "Koel", "year": 2015})
	client.AssertDatabaseHas("songs", db.Values{
		"title":       "Amet",
		"artist_name": "Koel",
		"album_name":  "Koel Testing Vol. 1",
		"track":       5,
		"disc":        3,
		"mime_type":   "audio/flac",
	})
	client.AssertDatabaseHas("songs", db.Values{"title": "back-in-black", "artist_name": "Unknown Artist"})
	client.AssertDatabaseMissing("songs", db.Values{"title": "fake"})
}

func TestScanningStoresTheAlbumCover(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	client.Create(factories.User)

	client.Command("scan testdata/songs").AssertSuccessful()

	album, err := model.Query[models.Album]().WhereEq("name", "Koel Testing Vol. 1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if album.Cover == nil {
		t.Fatal("the album has no cover")
	}

	client.Disk("local").AssertExists(*album.Cover)
}

func TestScanningAgainSkipsUnchangedFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	client.Create(factories.User)

	client.Command("scan testdata/songs").AssertSuccessful()
	client.Command("scan testdata/songs").
		AssertSuccessful().
		AssertErrorOutputContains("0 added, 0 updated, 9 unchanged, 1 failed")

	client.AssertDatabaseCount("songs", 9)
}
