package feature_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json/jsontext"
	"image"
	"image/png"
	"net/http"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/values"
)

func pngDataURI() string {
	var contents bytes.Buffer
	if err := png.Encode(&contents, image.NewRGBA(image.Rect(0, 0, 10, 10))); err != nil {
		panic(err)
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(contents.Bytes())
}

func play(client *laraveltest.Client, user models.User, song models.Song, count int64) {
	client.Create(factories.Interaction.For(user, "user").For(song, "song"), func(interaction *models.Interaction) { interaction.PlayCount = count })
}

func storedImages(client *laraveltest.Client) int {
	count := 0
	for _, err := range client.Disk("images").AllFiles(client.Context(), "") {
		if err != nil {
			panic(err)
		}
		count++
	}

	return count
}

func prefer(key, value string) func(*models.User) {
	return func(user *models.User) {
		user.StoredPreferences = new(values.Lenient[map[string]jsontext.Value]{V: map[string]jsontext.Value{key: jsontext.Value(value)}})
	}
}

func TestAlbumsAndArtistsAreListedPageByPageUnderEverySort(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	albums := client.CreateMany(61, factories.Album)
	artistIDs := make([]string, len(albums))
	for i, album := range albums {
		artistIDs[i] = album.ArtistID
	}
	client.Create(factories.Rating.For(user, "user").For(albums[3], "rateable"))
	client.Create(factories.Favorite.For(user, "user").For(albums[7], "favoriteable"))
	client.Create(factories.Rating.For(user, "user").For(albums[3].Artist, "rateable"))
	client.Create(factories.Favorite.For(user, "user").For(albums[7].Artist, "favoriteable"))
	client = client.ActingAs(&user)
	slices.Sort(artistIDs)

	for kind, list := range map[string]struct {
		sorts []string
		want  []string
	}{
		"albums":  {[]string{"name", "artist_name", "year", "created_at", "length", "rating", "favorite"}, keysOf(albums)},
		"artists": {[]string{"name", "created_at", "rating", "favorite"}, artistIDs},
	} {
		slices.Sort(list.want)
		client.GetJSON("/api/"+kind+"?page=2").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("meta.from", 61)

		for _, sort := range list.sorts {
			for _, order := range []string{"asc", "desc"} {
				ids := walkPages(client, "/api/"+kind+"?sort="+sort+"&order="+order)
				slices.Sort(ids)

				if !slices.Equal(ids, list.want) {
					t.Errorf("sorting %s by %s %s lists %d, not each of the 61 once", kind, sort, order, len(ids))
				}
			}
		}
	}
}

func TestAlbumsCanBeNarrowedToFavorites(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	albums := client.CreateMany(2, factories.Album)
	client.Create(factories.Favorite.For(user, "user").For(albums[1], "favoriteable"))

	client.ActingAs(&user).GetJSON("/api/albums?favorites_only=true").
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", albums[1].ID).
		AssertJSONPath("data.0.favorite", true)
}

func TestOthersAlbumsShowOnlyWithPublicMediaOnPlus(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner := client.Create(factories.User)
	album := client.Create(factories.Album.For(owner, "user"))
	client.Create(factories.Song.For(album, "album").State(factories.OwnedBy(owner), factories.PublicSong))
	private := client.Create(factories.Album.For(owner, "user"))
	user := client.Create(factories.User.State(factories.InOrganizationOf(owner)))
	withoutPublicMedia := client.Create(factories.User.State(factories.InOrganizationOf(owner)), prefer("include_public_media", "false"))

	client.ActingAs(&user).GetJSON("/api/albums/"+album.ID).AssertOK().AssertJSONPath("is_external", true)
	client.ActingAs(&user).GetJSON("/api/albums").AssertJSONCount("data", 1)
	client.ActingAs(&user).GetJSON("/api/albums/" + private.ID).AssertNotFound()

	client.ActingAs(&withoutPublicMedia).GetJSON("/api/albums/" + album.ID).AssertNotFound()
	client.ActingAs(&withoutPublicMedia).GetJSON("/api/albums").AssertJSONCount("data", 0)
}

func TestAnAlbumsSongsAreListedInDiscAndTrackOrder(t *testing.T) {
	client := tests.New(t)
	album := client.Create(factories.Album)
	trackOf := func(disc, track int64) models.Song {
		return client.Create(factories.Song.For(album, "album"), func(song *models.Song) { song.Disc, song.Track = disc, &track })
	}
	last := trackOf(2, 1)
	second := trackOf(1, 2)
	first := trackOf(1, 1)
	client.Create(factories.Song)

	assertIDs(t, listedIDs(tests.LogIn(client), "/api/albums/"+album.ID+"/songs"), first.ID, second.ID, last.ID)
}

func TestRandomAlbumsFillTheLimitWhenOneHasManySongs(t *testing.T) {
	client := tests.New(t)
	crowded := client.Create(factories.Album)
	client.CreateMany(100, factories.Song.For(crowded, "album"))
	client.CreateMany(2, factories.Song)

	tests.LogIn(client).GetJSON("/api/albums/random").AssertOK().AssertJSONCount("", 3)
}

func TestAnAlbumIsUpdatedWithACoverAndASafeDescription(t *testing.T) {
	client := adminClient(t)
	artist := namedArtist(client, "Artist")
	album := albumBy(client, artist, "Old Name")
	song := songOn(client, album, artist)

	client.PutJSON("/api/albums/"+album.ID, map[string]any{
		"name": "New Name", "year": 2020, "cover": pngDataURI(), "description": "<p>Hi</p><script>x</script>",
	}).
		AssertOK().
		AssertJSON(map[string]any{"name": "New Name", "year": 2020, "description": "<p>Hi</p>", "permissions": map[string]any{"edit": true}}).
		AssertJSONPathWhere("cover", func(url string) bool { return strings.HasSuffix(url, ".webp") })

	if name := reloadedSong(t, client, song.ID).AlbumName; name == nil || *name != "New Name" {
		t.Errorf("the song still names its album %v", name)
	}

	client.PatchJSON("/api/albums/"+album.ID, map[string]any{"name": "New Name"}).
		AssertJSONPath("description", "<p>Hi</p>").
		AssertJSONPathWhere("cover", func(url *string) bool { return url != nil })

	client.PutJSON("/api/albums/"+album.ID, map[string]any{"name": "New Name", "cover": "", "description": ""}).
		AssertJSONPath("cover", nil).
		AssertJSONPath("small_cover", nil)

	if count := storedImages(client); count != 0 {
		t.Errorf("%d files of the removed cover stayed", count)
	}
}

func TestACoverMustBeBase64DataAndMayExceedTwoMegabytes(t *testing.T) {
	client := adminClient(t)
	album := client.Create(factories.Album)

	client.PutJSON("/api/albums/"+album.ID, map[string]any{"name": "Name", "cover": strings.Repeat("%", 3<<20)}).
		AssertInvalidMessage("cover", "Invalid image for cover")
}

func TestANameTakenByAnotherAlbumOfTheArtistConflicts(t *testing.T) {
	client := adminClient(t)
	artist := namedArtist(client, "Artist")
	album := albumBy(client, artist, "First")
	albumBy(client, artist, "Second")
	albumBy(client, namedArtist(client, "Someone Else"), "Third")

	client.PutJSON("/api/albums/"+album.ID, map[string]any{"name": "SECOND"}).
		AssertStatus(http.StatusConflict).
		AssertJSONPath("message", "An album with the same name already exists for this artist.")
	client.PutJSON("/api/albums/"+album.ID, map[string]any{"name": "Third"}).AssertOK()
}

func TestMergingAlbumsMovesSongsAndFavoritesToTheKeptOne(t *testing.T) {
	client := tests.New(t)
	admin := adminOf(client)
	artist := namedArtist(client, "Artist")
	source, target := albumBy(client, artist, "First"), albumBy(client, artist, "Second")
	song := songOn(client, source, artist)
	client.Create(factories.Favorite.For(admin, "user").For(source, "favoriteable"))
	for _, album := range []models.Album{source, target} {
		client.Create(factories.Rating.For(admin, "user").For(album, "rateable"), func(rating *models.Rating) { rating.Rating = int64(len(album.StoredName) - 2) })
	}

	client.ActingAs(&admin).PutJSON("/api/albums/"+source.ID, map[string]any{"name": "second", "merge": true}).
		AssertOK().
		AssertJSONPath("id", target.ID).
		AssertJSONPath("name", "Second").
		AssertJSONPath("favorite", true).
		AssertJSONPath("rating", 4)

	client.AssertModelMissing(&source)
	client.AssertDatabaseHas("songs", map[string]any{"id": song.ID, "album_id": target.ID, "album_name": "Second"})
	client.AssertDatabaseCount("ratings", 1)
}

func TestOnPlusOnlyTheOwnerUpdatesAnAlbumAndMergesOnlyTheirOwn(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner, admin := client.Create(factories.User), adminOf(client)
	artist := namedArtist(client, "Artist")
	album := client.Create(factories.Album.For(artist, "artist").For(owner, "user"), func(album *models.Album) { album.StoredName = "Mine" })
	client.Create(factories.Album.For(artist, "artist").For(admin, "user"), func(album *models.Album) { album.StoredName = "Theirs" })

	client.ActingAs(&admin).PutJSON("/api/albums/"+album.ID, map[string]any{"name": "Renamed"}).AssertForbidden()
	client.ActingAs(&owner).PutJSON("/api/albums/"+album.ID, map[string]any{"name": "theirs", "merge": true}).AssertInvalid("name")
	client.ActingAs(&owner).PutJSON("/api/albums/"+album.ID, map[string]any{"name": "Renamed"}).AssertOK().AssertJSONPath("name", "Renamed")
}

func TestAnAlbumsThumbnailIsMadeWhenMissing(t *testing.T) {
	client := adminClient(t)
	album := client.Create(factories.Album)

	client.GetJSON("/api/albums/"+album.ID+"/thumbnail").AssertOK().AssertJSONPath("thumbnailUrl", nil)
	client.PutJSON("/api/albums/"+album.ID, map[string]any{"name": "Name", "cover": pngDataURI()}).AssertOK()
	client.GetJSON("/api/album/"+album.ID+"/thumbnail").AssertOK().AssertJSONPathWhere("thumbnailUrl", func(url string) bool { return strings.Contains(url, "_thumb") })

}

func TestAnSVGCoverIsStoredCleanAndKeptWithoutSmallerCopies(t *testing.T) {
	client := adminClient(t)
	album := client.Create(factories.Album)
	svg := `<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"><script>alert(2)</script><rect width="1" height="1"/></svg>`

	cover := client.PutJSON("/api/albums/"+album.ID, map[string]any{
		"name": "Name", "cover": "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg)),
	}).
		AssertOK().
		AssertNothingReported().
		JSON[map[string]any]()["cover"].(string)

	if !strings.HasSuffix(cover, ".svg") {
		t.Fatalf("the cover was stored as %s", cover)
	}

	client.Get(cover[strings.Index(cover, "/storage/"):]).
		AssertOK().
		AssertHeader("Content-Type", "image/svg+xml").
		AssertSee(`<rect width="1" height="1">`).
		AssertDontSee("alert")
	client.GetJSON("/api/albums/"+album.ID+"/thumbnail").AssertOK().AssertJSONPath("thumbnailUrl", nil)

	if count := storedImages(client); count != 1 {
		t.Errorf("%d images were stored", count)
	}
}
