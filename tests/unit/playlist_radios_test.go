package unit_test

import (
	"strings"
	"testing"
	"testing/synctest"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/processtest"

	"app/database/factories"
	"app/models"
	"app/services/playlistradios"
	"app/tests"
)

func TestAPlayingStationEndsWhenItsPlaylistIsDeleted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const songCount = 6
		sevenSeconds := strings.Repeat("a", 7*16_000)

		client := tests.New(t, laraveltest.Env(map[string]string{"FFMPEG_PATH": "/bin/sh"}))
		processtest.New(client).Respond("*libmp3lame*", processtest.Result{Output: sevenSeconds})
		owner := client.Create(factories.User)
		playlist := client.Create(factories.PlaylistOwnedBy(owner))
		for range songCount {
			song := client.Create(factories.Song, func(song *models.Song) { song.OwnerID, song.Length = &owner.ID, 7 })
			client.Create(factories.PlaylistEntry.For("playlist", playlist).For("song", song).For("user", owner))
		}
		radio, err := playlistradios.Start(client.Context(), models.RadioSourceOfPlaylist(playlist))
		if err != nil {
			t.Fatal(err)
		}

		heard := 0
		for segment := range playlistradios.TuneIn(client.Context(), radio) {
			if heard == 0 {
				if err := model.Delete(client.Context(), &playlist); err != nil {
					t.Fatal(err)
				}
			}
			heard += len(segment.Audio)
		}

		if heard == 0 || heard >= songCount*len(sevenSeconds) {
			t.Fatalf("heard %d bytes", heard)
		}
	})
}
