package feature_test

import (
	"sync/atomic"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/services/library"
	"app/tests"
)

func fillLibrary(client *laraveltest.Client, user models.User, count int) {
	for range count {
		album := client.Create(factories.Album.For("user", user))
		song := songOn(client, album, *album.Artist, func(song *models.Song) { song.OwnerID = &user.ID })
		attachGenre(client, song, client.Create(factories.Genre))
		play(client, user, song, 1)
	}
}

func fillPlaylists(client *laraveltest.Client, user models.User, count int) {
	client.CreateMany(count, factories.PlaylistOwnedBy(user))
}

func fillOrganization(client *laraveltest.Client, user models.User, count int) {
	client.CreateMany(count, factories.UserWithRole(enums.RoleUser).State(factories.InOrganizationOf(user)))
}

func fillStationsAndPodcasts(client *laraveltest.Client, user models.User, count int) {
	client.CreateMany(count, factories.RadioStation.For("user", user))
	client.CreateMany(count, factories.PodcastSubscription.For("user", user))
}

func TestListsTakeNoQueryOfTheirOwnPerRecord(t *testing.T) {
	for path, fill := range map[string]func(*laraveltest.Client, models.User, int){
		"/api/songs":    fillLibrary,
		"/api/albums":   fillLibrary,
		"/api/artists":  fillLibrary,
		"/api/genres":   fillLibrary,
		"/api/overview": fillLibrary,
		"/api/queue/fetch?order=asc&sort=title&limit=50": fillLibrary,
		"/api/playlists":      fillPlaylists,
		"/api/users":          fillOrganization,
		"/api/podcasts":       fillStationsAndPodcasts,
		"/api/radio/stations": fillStationsAndPodcasts,
	} {
		t.Run(path, func(t *testing.T) {
			assertNoQueryPerRecord(t, path, fill, false)
		})
		t.Run(path+" on Plus", func(t *testing.T) {
			assertNoQueryPerRecord(t, path, fill, true)
		})
	}
}

func assertNoQueryPerRecord(t *testing.T, path string, fill func(*laraveltest.Client, models.User, int), isPlus bool) {
	t.Helper()

	var count atomic.Int64
	client := tests.New(t, tests.CountQueries(&count))
	if isPlus {
		client = tests.Plus(client)
	}

	user := adminOf(client)
	queriesWith := func(added int) int64 {
		fill(client, user, added)
		if err := library.MarkChanged(client.Context()); err != nil {
			t.Fatal(err)
		}

		count.Store(0)
		client.ActingAs(&user).GetJSON(path).AssertOK()

		return count.Load()
	}

	const added = 8
	if few, many := queriesWith(6), queriesWith(added); many >= few+added {
		t.Errorf("the list took %d queries, then %d with %d more records", few, many, added)
	}
}

func TestChangingManySongsTakesTheSameChecksAsChangingOne(t *testing.T) {
	var count atomic.Int64
	client := tests.Plus(tests.New(t, tests.CountQueries(&count)))
	user := client.Create(factories.User)
	songs := client.CreateMany(10, factories.Song.State(factories.OwnedBy(user)))
	client = client.ActingAs(&user)
	queriesToPublicize := func(songs []models.Song) int64 {
		count.Store(0)
		client.PutJSON("/api/songs/publicize", map[string]any{"songs": keysOf(songs)}).AssertNoContent()

		return count.Load()
	}

	if one, many := queriesToPublicize(songs[:1]), queriesToPublicize(songs[1:]); one != many {
		t.Errorf("one song took %d queries, nine took %d", one, many)
	}
}
