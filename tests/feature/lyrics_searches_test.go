package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/services/library"
	"app/tests"
)

type lyricsMatch struct {
	Song identified `json:"song"`
	Line string     `json:"line"`
}

func sung(lyrics string) func(*models.Song) {
	return func(song *models.Song) { song.StoredLyrics = lyrics }
}

func searchLyrics(client *laraveltest.Client, terms string) []lyricsMatch {
	return client.GetJSON("/api/search?q=" + terms).AssertOK().JSON[struct {
		LyricsMatches []lyricsMatch `json:"lyrics_matches"`
	}]().LyricsMatches
}

func TestALyricsSearchGivesOtherSongsWithTheLine(t *testing.T) {
	client, _ := withSearchIndex(t)
	client = tests.LogIn(client)
	song := client.Create(factories.Song, titled("Mary"), sung("[00:01.00]<00:01.00>Mary <00:01.50>had\n[00:02.00]A little lamb"))
	client.Create(factories.Song, titled("Little Lamb"), sung("A little lamb"))

	if found := searchLyrics(client, "litle+lamb"); len(found) != 1 || found[0] != (lyricsMatch{identified{song.ID}, "A little lamb"}) {
		t.Errorf("found %+v", found)
	}

	for _, terms := range []string{"lamb", "lamb%27s", "00+01"} {
		if found := searchLyrics(client, terms); len(found) != 0 {
			t.Errorf("%s found %+v", terms, found)
		}
	}

	assertIDs(t, listedIDs(client, "/api/search/songs?q=mary+had"))
}

func TestALyricsSearchGivesFiveSongsOfThoseTheUserMaySee(t *testing.T) {
	client, _ := withSearchIndex(t)
	client = tests.Plus(client)
	user := client.Create(factories.User)
	colleague := client.Create(factories.User.State(factories.InOrganizationOf(user)))
	lamb := sung("A little lamb")
	client.Create(factories.Song.State(factories.OwnedBy(colleague)), lamb)
	shared := client.Create(factories.Song.State(factories.OwnedBy(colleague), factories.PublicSong), lamb)
	client = client.ActingAs(&user)

	if found := searchLyrics(client, "little+lamb"); len(found) != 1 || found[0].Song.ID != shared.ID {
		t.Errorf("found %+v", found)
	}

	client.CreateMany(5, factories.Song.State(factories.OwnedBy(user)), lamb)

	if found := searchLyrics(client, "little+lamb"); len(found) != 5 {
		t.Errorf("found %d songs", len(found))
	}
}

func TestChangedLyricsAreFound(t *testing.T) {
	client, _ := withSearchIndex(t)
	client = tests.LogIn(client)
	song := client.Create(factories.Song, sung("A little lamb"))

	if err := library.UpdateLyrics(client.Context(), &song, "Humpty Dumpty sat on a wall"); err != nil {
		t.Fatal(err)
	}

	if found := searchLyrics(client, "humpty+dumpty"); len(found) != 1 {
		t.Errorf("found %+v", found)
	}
}

func TestTheDatabaseEngineLeavesLyricsOut(t *testing.T) {
	client := tests.LogIn(tests.New(t, laraveltest.Env(map[string]string{"SEARCH_ENGINE": "database"})))
	client.Create(factories.Song, titled("Mary"), sung("A little lamb"))

	if found := searchLyrics(client, "little+lamb"); len(found) != 0 {
		t.Errorf("found %+v", found)
	}
	assertIDs(t, listedIDs(client, "/api/search/songs?q=little+lamb"))
}
