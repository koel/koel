package unit_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/support"
	"app/tests"
)

func TestASongGetsItsPathHashOnCreateAndWhenThePathChanges(t *testing.T) {
	client := tests.New(t)
	song := client.Create(factories.Song, func(song *models.Song) { song.Path = "/music/foo.mp3" })

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "path_hash": support.SimpleHash("/music/foo.mp3")})

	if err := model.Update(client.Context(), &song, db.Values{"path": "/music/bar.mp3"}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "path_hash": support.SimpleHash("/music/bar.mp3")})
}

func TestASongGetsItsSortTitleOnCreateAndWhenTheTitleChanges(t *testing.T) {
	client := tests.New(t)
	song := client.Create(factories.Song, func(song *models.Song) { song.StoredTitle = "The Song" })

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "title_sort": "Song, The"})

	if err := model.Update(client.Context(), &song, db.Values{"title": "A Better Song"}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "title_sort": "Better Song, A"})
}

func TestATaggedSortTitleStaysWhenTheTitleChanges(t *testing.T) {
	client := tests.New(t)
	song := client.Create(factories.Song, func(song *models.Song) {
		song.StoredTitle = "The Song"
		song.TitleSort = "Tagged Sort Title"
	})

	if err := model.Update(client.Context(), &song, db.Values{"title": "A Better Song"}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "title_sort": "Tagged Sort Title"})
}
