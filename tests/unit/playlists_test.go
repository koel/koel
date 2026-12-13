package unit_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/services/playlists"
	"app/tests"
)

func playlistWithSongs(t *testing.T, client *laraveltest.Client, count int) (models.User, models.Playlist) {
	t.Helper()
	user := client.Create(factories.User)
	playlist := client.Create(factories.PlaylistOwnedBy(user))
	for i := range count {
		song := client.Create(factories.Song, func(song *models.Song) { song.ID = songID(i) })
		client.Create(factories.PlaylistEntry.For("playlist", playlist).For("song", song).For("user", user), func(entry *models.PlaylistEntry) {
			entry.Position = int64(i + 1)
		})
	}

	return user, playlist
}

func songID(number int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", number) }

func songIDs(numbers ...int) []string {
	ids := make([]string, len(numbers))
	for i, number := range numbers {
		ids[i] = songID(number)
	}

	return ids
}

func assertPlaylistHolds(t *testing.T, client *laraveltest.Client, playlist models.Playlist, want []string) {
	t.Helper()

	entries, err := model.Query[models.PlaylistEntry]().WhereEq("playlist_id", playlist.ID).OrderBy("position").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	ids := make([]string, len(entries))
	for i, entry := range entries {
		ids[i] = entry.SongID
		if entry.Position != int64(i+1) {
			t.Errorf("the song at index %d has the position %d", i, entry.Position)
		}
	}

	if !slices.Equal(ids, want) {
		t.Errorf("the playlist holds\n%s\nwant\n%s", strings.Join(ids, "\n"), strings.Join(want, "\n"))
	}
}

func TestMovingSongsClosesTheGapsTheyLeave(t *testing.T) {
	for name, scenario := range map[string]struct {
		moving    []int
		target    int
		placement enums.Placement
		want      []int
	}{
		"up after the first":           {[]int{4, 5}, 0, enums.PlaceAfter, []int{0, 4, 5, 1, 2, 3}},
		"to the start":                 {[]int{3, 4}, 0, enums.PlaceBefore, []int{3, 4, 0, 1, 2, 5}},
		"to the end":                   {[]int{0, 1}, 5, enums.PlaceAfter, []int{2, 3, 4, 5, 0, 1}},
		"from both sides, before":      {[]int{5, 1}, 3, enums.PlaceBefore, []int{0, 2, 5, 1, 3, 4}},
		"from both sides, after":       {[]int{0, 5}, 2, enums.PlaceAfter, []int{1, 2, 0, 5, 3, 4}},
		"next to one of the moving":    {[]int{1, 2}, 2, enums.PlaceBefore, []int{0, 1, 2, 3, 4, 5}},
		"a song listed twice":          {[]int{0, 0}, 3, enums.PlaceBefore, []int{1, 2, 0, 3, 4, 5}},
		"a song outside the playlist":  {[]int{99, 2}, 0, enums.PlaceBefore, []int{2, 0, 1, 3, 4, 5}},
		"to a target it does not hold": {[]int{2}, 99, enums.PlaceBefore, []int{0, 1, 2, 3, 4, 5}},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			user, playlist := playlistWithSongs(t, client, 6)

			err := playlists.MoveSongs(client.Context(), playlist, user, songIDs(scenario.moving...), songID(scenario.target), scenario.placement)
			if err != nil {
				t.Fatal(err)
			}

			assertPlaylistHolds(t, client, playlist, songIDs(scenario.want...))
		})
	}
}

func TestMoreSongsThanOneQueryTakesKeepTheirOrder(t *testing.T) {
	client := tests.New(t)
	user, playlist := playlistWithSongs(t, client, 2)
	album := client.Create(factories.Album)
	want := songIDs(0, 1)
	number := 1
	client.InsertMany(1100, factories.Song.For("album", album).For("artist", album.Artist), func(song *models.Song) {
		number++
		song.ID = songID(number)
		want = append(want, song.ID)
	})

	if err := playlists.AddSongs(client.Context(), playlist, user, append(want[1100:], want[1:1100]...), false); err != nil {
		t.Fatal(err)
	}

	assertPlaylistHolds(t, client, playlist, slices.Concat(want[:2], want[1100:], want[2:1100]))
}
