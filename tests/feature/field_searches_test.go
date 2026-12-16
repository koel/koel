package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/search"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type fieldResults struct {
	Songs         []identified `json:"songs"`
	Artists       []identified `json:"artists"`
	Albums        []identified `json:"albums"`
	LyricsMatches []identified `json:"lyrics_matches"`
}

func searchExcerpt(client *laraveltest.Client, terms string) fieldResults {
	return client.GetJSON("/api/search?q=" + url.QueryEscape(terms)).AssertOK().JSON[fieldResults]()
}

func onTrack(track int64) func(*models.Song) {
	return func(song *models.Song) { song.Track = &track }
}

func logInWithOwnArtists(t *testing.T) (*laraveltest.Client, func(*models.Artist)) {
	t.Helper()

	client, _ := withSearchIndex(t)
	user := client.Create(factories.User)

	return client.ActingAs(&user), func(artist *models.Artist) { artist.UserID = user.ID }
}

func TestFieldsNarrowASearchDown(t *testing.T) {
	client, own := logInWithOwnArtists(t)
	skidRow, choir := namedArtist(client, "Skid Row", own), namedArtist(client, "The Choir", own)
	debut, carols := albumBy(client, skidRow, "Debut"), albumBy(client, choir, "Carols")
	life := songOn(client, debut, skidRow, titled("18 and Life"), onTrack(2), sung("A little lamb"))
	gone := songOn(client, debut, skidRow, titled("Gone"), onTrack(1), sung("Twinkle, twinkle"))
	carol := songOn(client, carols, choir, titled("18 and Life"), sung("A little lamb"))

	for terms, want := range map[string][]string{
		"Artist: skid row":                  {gone.ID, life.ID},
		"artist:Skid Row 18 and Life":       {life.ID},
		"18 and life album:carols":          {carol.ID},
		"album:Debut artist:choir":          nil,
		"lyrics:little lamb artist:choir":   {carol.ID},
		"gone lyrics:twinkle":               {gone.ID},
		`artist:"Skid Row 18" lyrics:"lamb`: nil,
		"artist:":                           nil,
	} {
		t.Run(terms, func(t *testing.T) {
			assertIDs(t, listedIDs(client, "/api/search/songs?q="+url.QueryEscape(terms)), want...)
			assertIDs(t, idsOf(searchExcerpt(client, terms).Songs), want...)
		})
	}

	found := searchExcerpt(client, "artist:choir album:carols lyrics:little lamb")
	assertIDs(t, idsOf(found.Artists), choir.ID)
	assertIDs(t, idsOf(found.Albums), carols.ID)
	if len(found.LyricsMatches) != 0 {
		t.Error("the song is shown twice")
	}
}

func TestSongsOfABetterMatchingArtistComeFirst(t *testing.T) {
	client, own := logInWithOwnArtists(t)
	tribute, queen := namedArtist(client, "Queen Tribute Band", own), namedArtist(client, "Queen", own)
	cover := songOn(client, albumBy(client, tribute, "Aardvark"), tribute)
	original := songOn(client, albumBy(client, queen, "Jazz"), queen)

	assertIDs(t, listedIDs(client, "/api/search/songs?q=artist:queen"), original.ID, cover.ID)
}

func TestANameEndsWhereSongsAreFound(t *testing.T) {
	client, own := logInWithOwnArtists(t)
	queen, duo := namedArtist(client, "Queen", own), namedArtist(client, "Queen + Adam Lambert", own)
	magic := songOn(client, albumBy(client, queen, "Magic"), queen, titled("A Kind of Magic"))
	songOn(client, albumBy(client, duo, "Live"), duo, titled("Love Kills"))

	assertIDs(t, listedIDs(client, "/api/search/songs?q=artist:queen+a+kind+of+magic"), magic.ID)
}

func TestAnAlbumIsFoundByItsNameOnly(t *testing.T) {
	client, own := logInWithOwnArtists(t)
	artist := namedArtist(client, "Metallica", own)
	load := client.Create(factories.Album.For(artist, "artist"), func(album *models.Album) {
		album.StoredName, album.ArtistName, album.UserID = "Load", new("Metallica"), artist.UserID
	})
	songOn(client, load, artist)
	song := songOn(client, albumBy(client, artist, "Metallica"), artist)

	assertIDs(t, listedIDs(client, "/api/search/songs?q=album:metallica"), song.ID)
}

func TestManyBetterMatchesOfOthersDoNotHideAFieldsSongs(t *testing.T) {
	client, own := logInWithOwnArtists(t)
	queen, choir := namedArtist(client, "Queen", own), namedArtist(client, "The Choir", own)
	live := albumBy(client, queen, "Live at Wembley Stadium")
	song := songOn(client, live, queen, titled("Yesterday"), sung("Easy game to play, with love in it"))
	muted := client.WithContext(search.Muted)
	muted.CreateMany(100, factories.Album.For(choir, "artist"), func(album *models.Album) { album.StoredName = "Live" })
	muted.CreateMany(200, factories.Song.For(choir, "artist"), sung("Love love love"))
	client.Command("koel:search:import").AssertSuccessful()

	for _, terms := range []string{"artist:queen+album:live", "yesterday+lyrics:love"} {
		assertIDs(t, listedIDs(client, "/api/search/songs?q="+terms), song.ID)
	}
}

func TestAlbumsWithTheSameNameStayApart(t *testing.T) {
	client, own := logInWithOwnArtists(t)
	weezer := namedArtist(client, "Weezer", own)
	blue, green := albumBy(client, weezer, "Weezer"), albumBy(client, weezer, "Weezer")
	for _, track := range []int64{1, 2} {
		songOn(client, blue, weezer, onTrack(track))
		songOn(client, green, weezer, onTrack(track))
	}

	songs := client.GetJSON("/api/search/songs?q=artist:weezer").AssertOK().JSON[[]struct {
		AlbumID string `json:"album_id"`
	}]()
	if songs[0] != songs[1] || songs[2] != songs[3] {
		t.Errorf("found %v", songs)
	}
}

func TestFieldsLeaveOutSongsTheUserMayNotSee(t *testing.T) {
	client, _ := withSearchIndex(t)
	client = tests.Plus(client)
	user := client.Create(factories.User)
	colleague := client.Create(factories.User.State(factories.InOrganizationOf(user)))
	artist := namedArtist(client, "Skid Row", func(artist *models.Artist) { artist.UserID = colleague.ID })
	song := factories.Song.For(artist, "artist").State(factories.OwnedBy(colleague))
	client.Create(song)
	shared := client.Create(song.State(factories.PublicSong))

	assertIDs(t, listedIDs(client.ActingAs(&user), "/api/search/songs?q=artist:skid+row"), shared.ID)
}

func TestATitleWithAFieldNameIsFound(t *testing.T) {
	client, _ := withSearchIndex(t)
	client = tests.LogIn(client)
	song := client.Create(factories.Song, titled("Album: The Song"))

	for _, terms := range []string{"Album: The Song", `"Album: The Song"`} {
		assertIDs(t, listedIDs(client, "/api/search/songs?q="+url.QueryEscape(terms)), song.ID)
	}
}
