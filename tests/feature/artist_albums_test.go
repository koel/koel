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
	client.Create(factories.Album.For("artist", artist), func(album *models.Album) { album.Name = "Ziggy" })
	client.Create(factories.Album.For("artist", artist), func(album *models.Album) { album.Name = "Aladdin" })
	client.Create(factories.Album)

	client.GetJSON("/api/artists/"+artist.ID.String()+"/albums").
		AssertOK().
		AssertJSONCount("", 2).
		AssertJSON([]any{
			map[string]any{"type": "albums", "name": "Aladdin", "artist_id": artist.ID.String()},
			map[string]any{"type": "albums", "name": "Ziggy", "artist_id": artist.ID.String()},
		}).
		AssertJSONMissingPath("0.songs")
}

func TestAnArtistWithoutAlbumsHasAnEmptyList(t *testing.T) {
	client := tests.New(t)
	artist := client.Create(factories.Artist)

	client.GetJSON("/api/artists/" + artist.ID.String() + "/albums").AssertOK().AssertExactJSON([]any{})
}
