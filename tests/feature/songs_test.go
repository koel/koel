package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSongsAreListedPageByPage(t *testing.T) {
	client := tests.New(t)
	album := client.Create(factories.Album)
	client.CreateMany(51, factories.Song.For("album", album))

	tests.LogIn(client).GetJSON("/api/songs").
		AssertOK().
		AssertJSONCount("data", 50).
		AssertJSONPath("total", 51).
		AssertJSONPath("last_page", 2).
		AssertJSONPath("data.0.type", "songs").
		AssertJSONPath("data.0.album_artist_id", album.ArtistID).
		AssertJSONStructure(map[string]any{
			"data": map[string]any{"*": []any{
				"type", "id", "title", "lyrics", "album_id", "album_name", "artist_id", "artist_name",
				"album_artist_id", "album_artist_name", "album_cover", "length", "track", "disc", "year",
				"mime_type", "created_at",
			}},
		}).
		AssertJSONMissingPath("data.0.path")

	tests.LogIn(client).GetJSON("/api/songs?page=2").AssertOK().AssertJSONCount("data", 1)
}

func TestSongsAreOrderedByTitle(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Song, func(song *models.Song) { song.StoredTitle = "Zebra" })
	client.Create(factories.Song, func(song *models.Song) { song.StoredTitle = "Apple" })

	tests.LogIn(client).GetJSON("/api/songs").
		AssertJSONPath("data.0.title", "Apple").
		AssertJSONPath("data.1.title", "Zebra")
}
