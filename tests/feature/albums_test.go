package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAnAlbumIsShownWithItsSongsInTrackOrder(t *testing.T) {
	client := tests.New(t)
	album := client.Create(factories.Album)
	second := client.Create(factories.Song.For("album", album), func(song *models.Song) { song.Track = new(int64(2)) })
	first := client.Create(factories.Song.For("album", album), func(song *models.Song) { song.Track = new(int64(1)) })
	client.Create(factories.Song)

	client.GetJSON("/api/albums/"+album.ID.String()).
		AssertOK().
		AssertJSON(map[string]any{
			"type":      "albums",
			"id":        album.ID.String(),
			"name":      album.Name,
			"artist_id": album.ArtistID.String(),
			"songs": []any{
				map[string]any{"id": first.ID.String(), "album_artist_id": album.ArtistID.String()},
				map[string]any{"id": second.ID.String()},
			},
		}).
		AssertJSONCount("songs", 2)
}

func TestAMissingAlbumIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/albums/01a2704a-9445-7d70-ba8e-4e568c2189e8").AssertNotFound()
	client.GetJSON("/api/albums/not-a-uuid").AssertNotFound()
}
