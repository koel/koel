package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/search"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/services/library"
	"app/services/users"
	"app/tests"
)

func countFound[M any](t *testing.T, client *laraveltest.Client, terms string) int {
	t.Helper()

	keys, err := search.Query[M](terms).Keys(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return len(keys)
}

func named(name string) func(*models.Artist) {
	return func(artist *models.Artist) { artist.StoredName = name }
}

func TestAScanIndexesTheSongsWithTheirAlbumsAndArtistsAndDropsMissingOnes(t *testing.T) {
	client, _ := withSearchIndex(t)

	missing := client.Create(factories.Song, titled("Gone Missing"))
	configureMediaPath(t, client, mediaFolder(t))
	client.Travel(time.Minute)

	client.Command("koel:scan").AssertSuccessful()

	if countFound[models.Song](t, client, "") != 2 {
		t.Error("the scanned songs aren't the ones in the index")
	}
	if countFound[models.Artist](t, client, "Koel") == 0 || countFound[models.Album](t, client, "Koel") == 0 {
		t.Error("the albums and artists of scanned songs aren't in the index")
	}
	client.AssertModelMissing(&missing)
}

func TestDeletingSongsDropsTheSongsAndWhatTheyLeaveEmptyFromTheIndex(t *testing.T) {
	client, _ := withSearchIndex(t)
	artist := client.Create(factories.Artist, named("Radiohead"))
	album := client.Create(factories.Album.For("artist", artist), func(album *models.Album) { album.StoredName = "Kid A" })
	song := client.Create(factories.Song.For("album", album).For("artist", artist), titled("Idioteque"))

	if err := library.DeleteSongs(client.Context(), []string{song.ID}); err != nil {
		t.Fatal(err)
	}

	found := countFound[models.Song](t, client, "idioteque") + countFound[models.Album](t, client, "kid") +
		countFound[models.Artist](t, client, "radiohead")
	if found != 0 {
		t.Errorf("%d deleted items are still in the index", found)
	}
}

func TestPruningDropsTheRemovedAlbumsAndArtistsFromTheIndex(t *testing.T) {
	client, _ := withSearchIndex(t)
	artist := client.Create(factories.Artist, named("Radiohead"))
	client.Create(factories.Album.For("artist", artist))
	client.Travel(2 * time.Minute)

	if _, err := library.Prune(client.Context(), false); err != nil {
		t.Fatal(err)
	}

	if countFound[models.Album](t, client, "") != 0 || countFound[models.Artist](t, client, "radiohead") != 0 {
		t.Error("the pruned album or artist is still in the index")
	}
}

func TestEditedSongsAreFoundByTheirNewDetails(t *testing.T) {
	client, _ := withSearchIndex(t)
	user := adminOf(client)
	artist := client.Create(factories.Artist.For("user", user), named("Radiohead"))
	song := client.Create(factories.Song.For("artist", artist), titled("Idioteque"), func(song *models.Song) { song.OwnerID = new(user.ID) })

	client.ActingAs(&user).PutJSON("/api/songs", map[string]any{
		"songs": []string{song.ID},
		"data":  map[string]any{"title": "Teardrop", "artist_name": "Massive Attack", "album_name": "Mezzanine"},
	}).AssertOK()

	assertFound(t, client, "teardrop", song)
	assertFound(t, client, "idioteque")
	if countFound[models.Artist](t, client, "massive attack") != 1 || countFound[models.Album](t, client, "mezzanine") != 1 {
		t.Error("the album or the artist the edit made isn't in the index")
	}
	if countFound[models.Artist](t, client, "radiohead") != 0 {
		t.Error("the artist the edit emptied is still in the index")
	}
}

func TestRenamingAnArtistReindexesTheirSongsAndAlbums(t *testing.T) {
	client, _ := withSearchIndex(t)
	user := adminOf(client)
	artist := client.Create(factories.Artist.For("user", user), named("Prince"))
	album := client.Create(factories.Album.For("artist", artist).For("user", user))
	song := client.Create(factories.Song.For("artist", artist).For("album", album), titled("Kiss"), func(song *models.Song) { song.OwnerID = new(user.ID) })

	client.ActingAs(&user).PutJSON("/api/artists/"+artist.ID, map[string]any{"name": "Symbol"}).AssertOK()

	assertFound(t, client, "symbol kiss", song)
	if countFound[models.Album](t, client, "symbol") != 1 {
		t.Error("the album isn't found by its artist's new name")
	}
}

func TestMergingArtistsReindexesTheMovedSongs(t *testing.T) {
	client, _ := withSearchIndex(t)
	source := client.Create(factories.Artist, named("Prince"))
	target := client.Create(factories.Artist, named("Symbol"))
	song := client.Create(factories.Song.For("artist", source), titled("Kiss"))

	if err := library.MergeArtists(client.Context(), source, target); err != nil {
		t.Fatal(err)
	}

	assertFound(t, client, "symbol kiss", song)
}

func TestHandingOverALibraryIndexesWhatItMergesAndDropsTheUsersOwnThings(t *testing.T) {
	client, _ := withSearchIndex(t)
	client = tests.Plus(client)
	boss := admin(client)
	leaver := colleagueOf(client, boss, enums.RoleUser)
	listener := colleagueOf(client, boss, enums.RoleUser)
	ownedBy := func(user models.User) func(*models.Artist) {
		return func(artist *models.Artist) { artist.UserID = user.ID }
	}
	heirs := client.Create(factories.Artist, named("Queen"), ownedBy(boss))
	leavers := client.Create(factories.Artist, named("Queen"), ownedBy(leaver))
	song := songOn(client, albumBy(client, leavers, "Jazz"), leavers, titled("Mustapha"), func(song *models.Song) { song.OwnerID = &listener.ID })
	client.Create(factories.Favorite.For("user", listener).For("favoriteable", leavers))
	play(client, listener, song, 7)
	client.Create(factories.Album, albumNamed("Forgotten"), func(album *models.Album) { album.UserID = leaver.ID })
	client.Create(factories.RadioStation.For("user", leaver), station("Nightwave"))

	if err := users.Delete(client.Context(), leaver); err != nil {
		t.Fatal(err)
	}

	assertFound(t, client, "queen", song)
	if countFound[models.Artist](t, client, "queen") != 1 {
		t.Error("the merged artist is still in the index")
	}
	if countFound[models.Album](t, client, "forgotten")+countFound[models.RadioStation](t, client, "nightwave") != 0 {
		t.Error("what went with the user is still in the index")
	}
	client.AssertDatabaseHas("favorites", map[string]any{"user_id": listener.ID, "favoriteable_id": heirs.ID}).
		AssertDatabaseHas("interactions", map[string]any{"song_id": song.ID, "play_count": 7})
}
