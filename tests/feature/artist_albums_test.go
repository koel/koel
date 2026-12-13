package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAnArtistsAlbumsAreListedByName(t *testing.T) {
	client := tests.New(t)
	artist := client.Create(factories.Artist)
	client.Create(factories.Album.For("artist", artist), func(album *models.Album) { album.StoredName = "Ziggy" })
	client.Create(factories.Album.For("artist", artist), func(album *models.Album) { album.StoredName = "Aladdin" })
	client.Create(factories.Album)

	tests.LogIn(client).GetJSON("/api/artists/"+artist.ID+"/albums").
		AssertOK().
		AssertJSONCount("", 2).
		AssertJSON([]any{
			map[string]any{"type": "albums", "name": "Aladdin", "artist_id": artist.ID},
			map[string]any{"type": "albums", "name": "Ziggy", "artist_id": artist.ID},
		}).
		AssertJSONMissingPath("0.songs")
}

func TestAnArtistWithoutAlbumsHasAnEmptyList(t *testing.T) {
	client := tests.New(t)
	artist := client.Create(factories.Artist)

	tests.LogIn(client).GetJSON("/api/artists/" + artist.ID + "/albums").AssertOK().AssertExactJSON([]any{})
}
