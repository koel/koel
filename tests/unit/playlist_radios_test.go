package unit_test

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/processtest"

	"app/database/factories"
	"app/models"
	"app/repositories"
	"app/services/playlistradios"
	"app/services/viewers"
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

func TestAStandardPlaylistsStationHasTheSongsItsOwnerCanAccessInPlaylistOrder(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner := client.Create(factories.User)
	colleague := client.Create(factories.User.State(factories.InOrganizationOf(owner)))
	playlist := client.Create(factories.PlaylistOwnedBy(owner))
	songOf := func(user models.User) models.Song {
		return client.Create(factories.Song.State(factories.OwnedBy(user)))
	}
	last, private, first := songOf(owner), songOf(colleague), songOf(owner)
	for position, song := range []models.Song{last, private, first} {
		client.Create(factories.PlaylistEntry.For("playlist", playlist).For("song", song).For("user", owner), func(entry *models.PlaylistEntry) {
			entry.Position = int64(3 - position)
		})
	}
	viewer, err := viewers.Of(client.Context(), owner)
	if err != nil {
		t.Fatal(err)
	}

	songs, err := repositories.GetSongLengthsOfStandardPlaylist(client.Context(), viewer, playlist)
	if err != nil {
		t.Fatal(err)
	}

	ids := make([]string, len(songs))
	for i, song := range songs {
		ids[i] = song.ID
	}
	if want := []string{first.ID, last.ID}; !slices.Equal(ids, want) {
		t.Fatalf("got %v, want %v", ids, want)
	}
}
