package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOnlyStandardAlbumArtistsAreListed(t *testing.T) {
	client := tests.New(t)
	albumArtist := client.Create(factories.Artist)
	client.Create(factories.Album.For("artist", albumArtist))
	client.Create(factories.Artist)
	client.Create(factories.Album.For("artist", namedArtist(client, models.VariousArtistName)))

	client = tests.LogIn(client)
	client.GetJSON("/api/artists").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.id", albumArtist.ID)
	client.GetJSON("/api/artists/random").AssertOK().AssertJSONCount("", 1).AssertJSONPath("0.id", albumArtist.ID)
}

func TestAnArtistWithoutAnImageShowsTheCoverTheUserPlaysMostOrTheNewest(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	artist := client.Create(factories.Artist)
	albumWithCover := func(cover string, daysAgo int) models.Album {
		return client.Create(factories.Album.For("artist", artist), func(album *models.Album) {
			album.Cover = &cover
			album.CreatedAt = new(client.Now().AddDate(0, 0, -daysAgo))
		})
	}
	old := albumWithCover("old.webp", 10)
	albumWithCover("new.webp", 1)
	client = client.ActingAs(&user)
	coverIs := func(name string) func(string) bool {
		return func(url string) bool { return strings.HasSuffix(url, "/"+name) }
	}

	client.GetJSON("/api/artists/"+artist.ID).AssertOK().AssertJSONPathWhere("album_cover", coverIs("new.webp"))

	play(client, user, client.Create(factories.Song.For("album", old).For("artist", artist)), 5)
	client.GetJSON("/api/artists/"+artist.ID).AssertJSONPathWhere("album_cover", coverIs("old.webp"))

	withImage := client.Create(factories.Artist, func(artist *models.Artist) { artist.Image = new("image.webp") })
	client.Create(factories.Album.For("artist", withImage), func(album *models.Album) { album.Cover = new("cover.webp") })
	client.GetJSON("/api/artists/"+withImage.ID).
		AssertJSONPathWhere("image", coverIs("image.webp")).
		AssertJSONPath("album_cover", nil)
}

func TestAnArtistsAlbumsAndSongsIncludeWhatTheyAppearOn(t *testing.T) {
	client := tests.New(t)
	artist := namedArtist(client, "Artist")
	own := client.Create(factories.Album.For("artist", artist), func(album *models.Album) { album.StoredName, album.Year = "Own", new(int64(2000)) })
	compilation := client.Create(factories.Album, func(album *models.Album) { album.StoredName, album.Year = "Compilation", new(int64(1990)) })
	guestOnOwn := songOn(client, own, client.Create(factories.Artist))
	appearance := songOn(client, compilation, artist)
	client.Create(factories.Song.For("album", compilation))
	client = tests.LogIn(client)

	client.GetJSON("/api/artists/"+artist.ID+"/albums").
		AssertOK().
		AssertJSONCount("", 2).
		AssertJSONFragment(map[string]any{"id": own.ID}).
		AssertJSONFragment(map[string]any{"id": compilation.ID})
	client.GetJSON("/api/artists/"+artist.ID+"/songs").
		AssertOK().
		AssertJSONCount("", 2).
		AssertJSONFragment(map[string]any{"id": guestOnOwn.ID}).
		AssertJSONFragment(map[string]any{"id": appearance.ID})
}

func TestAnArtistIsUpdatedAndRenamedOnItsSongsAndAlbums(t *testing.T) {
	client := adminClient(t)
	artist := namedArtist(client, "Old Name")
	album := albumBy(client, artist, "Album")
	song := songOn(client, album, artist)

	client.PutJSON("/api/artists/"+artist.ID, map[string]any{"name": "New Name", "image": pngDataURI(), "description": "<b>Hi</b><script>x</script>"}).
		AssertOK().
		AssertJSON(map[string]any{"name": "New Name", "description": "<b>Hi</b>"}).
		AssertJSONPathWhere("image", func(url string) bool { return strings.HasSuffix(url, ".webp") })
	client.AssertDatabaseHas("songs", map[string]any{"id": song.ID, "artist_name": "New Name"})
	client.AssertDatabaseHas("albums", map[string]any{"id": album.ID, "artist_name": "New Name"})

	client.PutJSON("/api/artists/"+artist.ID, map[string]any{"name": "New Name", "image": ""}).AssertJSONPath("image", nil)
	if count := storedImages(client); count != 0 {
		t.Errorf("%d files of the removed image stayed", count)
	}
}

func TestAnArtistNameTakenConflictsUntilMerged(t *testing.T) {
	client := tests.New(t)
	admin := adminOf(client)
	source, target := namedArtist(client, "The Band"), namedArtist(client, "Band, The")
	namesake, kept := albumBy(client, source, "Hits"), albumBy(client, target, "hits")
	other := albumBy(client, source, "Rarities")
	song := songOn(client, namesake, source)
	client.Create(factories.Favorite.For("user", admin).For("favoriteable", source))
	client = client.ActingAs(&admin)

	client.PutJSON("/api/artists/"+source.ID, map[string]any{"name": "band, the"}).
		AssertStatus(http.StatusConflict).
		AssertJSONPath("message", "An artist with the same name already exists.")
	client.PutJSON("/api/artists/"+source.ID, map[string]any{"name": "band, the", "merge": true}).
		AssertOK().
		AssertJSONPath("id", target.ID).
		AssertJSONPath("favorite", true)

	client.AssertModelMissing(&source).AssertModelMissing(&namesake)
	client.AssertDatabaseHas("songs", map[string]any{"id": song.ID, "album_id": kept.ID, "artist_id": target.ID, "artist_name": "Band, The"})
	client.AssertDatabaseHas("albums", map[string]any{"id": other.ID, "artist_id": target.ID, "artist_name": "Band, The"})
}

func TestOnPlusArtistsAreEachUsersOwn(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner, stranger := client.Create(factories.User), adminOf(client)
	artist := client.Create(factories.Artist.For("user", owner), func(artist *models.Artist) { artist.StoredName = "Mine" })
	client.Create(factories.Artist.For("user", stranger), func(artist *models.Artist) { artist.StoredName = "Theirs" })

	client.ActingAs(&stranger).GetJSON("/api/artists/" + artist.ID).AssertNotFound()
	client.ActingAs(&stranger).PutJSON("/api/artists/"+artist.ID, map[string]any{"name": "Renamed"}).AssertForbidden()
	client.ActingAs(&owner).PutJSON("/api/artists/"+artist.ID, map[string]any{"name": "Theirs"}).
		AssertOK().
		AssertJSONPath("is_external", false).
		AssertJSONPath("permissions.edit", true)
}

func TestAnAlbumOfAnotherUserLendsNoCoverToTheArtist(t *testing.T) {
	client := tests.Plus(tests.New(t))
	user, other := client.Create(factories.User), client.Create(factories.User)
	artist := client.Create(factories.Artist.For("user", user))
	client.Create(factories.Album.For("artist", artist).For("user", other), func(album *models.Album) { album.Cover = new("private.webp") })

	client.ActingAs(&user).GetJSON("/api/artists/"+artist.ID).AssertOK().AssertJSONPath("album_cover", nil)
}
