package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/repositories"
	"app/tests"
)

type excerpt struct {
	Songs         []identified `json:"songs"`
	Artists       []identified `json:"artists"`
	Albums        []identified `json:"albums"`
	Podcasts      []identified `json:"podcasts"`
	RadioStations []identified `json:"radio_stations"`
}

func station(name string) func(*models.RadioStation) {
	return func(station *models.RadioStation) { station.Name = name }
}

func TestASearchOnlyFindsWhatTheUserMaySee(t *testing.T) {
	client := tests.Plus(tests.New(t))
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	colleague := client.Create(factories.User.State(factories.InOrganizationOf(user)))

	artist := client.Create(factories.Artist.For("user", user), named("Punk Band"))
	album := client.Create(factories.Album.For("user", user).For("artist", artist), albumNamed("Punk Album"))
	own := client.Create(factories.Song.State(factories.OwnedBy(user)), titled("Punk Song"))
	hiddenArtist := client.Create(factories.Artist.For("user", colleague), named("Punk Duo"))
	hiddenAlbum := client.Create(factories.Album.For("user", colleague).For("artist", hiddenArtist), albumNamed("Punk Single"))
	client.Create(factories.Song.For("album", hiddenAlbum).For("artist", hiddenArtist).State(factories.OwnedBy(colleague)), titled("Punk Secret"))
	client.Create(factories.Song.State(factories.OwnedBy(stranger), factories.PublicSong), titled("Punk Elsewhere"))

	podcast := func(podcast *models.Podcast) { podcast.Title = "Punk Talk" }
	subscribed := client.Create(factories.Podcast, podcast)
	client.Create(factories.PodcastSubscription.For("user", user).For("podcast", subscribed))
	client.Create(factories.PodcastSubscription.For("user", colleague).For("podcast", client.Create(factories.Podcast, podcast)))

	mine := client.Create(factories.RadioStation.For("user", user), station("Punk FM"))
	client.Create(factories.RadioStation.For("user", colleague), station("Punk Private"))
	client.Create(factories.RadioStation.For("user", stranger), station("Punk Foreign"), publicStation)

	found := client.ActingAs(&user).GetJSON("/api/search?q=punk").AssertOK().JSON[excerpt]()

	assertIDs(t, idsOf(found.Songs), own.ID)
	assertIDs(t, idsOf(found.Albums), album.ID)
	assertIDs(t, idsOf(found.Artists), artist.ID)
	assertIDs(t, idsOf(found.Podcasts), subscribed.ID)
	assertIDs(t, idsOf(found.RadioStations), mine.ID)
}

func TestASearchOfTheIndexOnlyFindsTheOrganizationsMediaAndEpisodes(t *testing.T) {
	client, _ := withSearchIndex(t)
	user, stranger := client.Create(factories.User), client.Create(factories.User)

	artist := client.Create(factories.Artist.For("user", user), named("Punk Band"))
	album := client.Create(factories.Album.For("user", user).For("artist", artist), albumNamed("Punk Album"))
	own := client.Create(factories.Song.State(factories.OwnedBy(user)), titled("Punk Song"))
	episode := client.Create(factories.Song, titled("Punk Talk"), episodeOf(client.Create(factories.Podcast).ID))
	foreignArtist := client.Create(factories.Artist.For("user", stranger), named("Punk Duo"))
	foreignAlbum := client.Create(factories.Album.For("user", stranger).For("artist", foreignArtist), albumNamed("Punk Single"))
	client.Create(factories.Song.For("album", foreignAlbum).For("artist", foreignArtist).State(factories.OwnedBy(stranger)), titled("Punk Elsewhere"))

	found := client.ActingAs(&user).GetJSON("/api/search?q=punk").AssertOK().JSON[excerpt]()

	assertIDs(t, idsOf(found.Songs), own.ID, episode.ID)
	assertIDs(t, idsOf(found.Albums), album.ID)
	assertIDs(t, idsOf(found.Artists), artist.ID)
}

func publicStation(station *models.RadioStation) { station.IsPublic = true }

func TestPublicStationsOfTheOrganizationShowUnlessTheUserLeavesPublicMediaOut(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	listener := client.Create(factories.User.State(factories.InOrganizationOf(owner)))
	loner := client.Create(factories.User.State(factories.InOrganizationOf(owner)), prefer("include_public_media", "false"))
	shared := client.Create(factories.RadioStation.For("user", owner), station("Punk FM"), publicStation)

	response := client.ActingAs(&listener).GetJSON("/api/search?q=punk").AssertOK()
	assertIDs(t, idsOf(response.JSON[excerpt]().RadioStations), shared.ID)
	response.AssertJSONPath("radio_stations.0.permissions.edit", false)

	assertIDs(t, idsOf(client.ActingAs(&loner).GetJSON("/api/search?q=punk").AssertOK().JSON[excerpt]().RadioStations))
}

func TestSongSearchesNeedTerms(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	song := client.Create(factories.Song, titled("Wonderwall"))

	assertIDs(t, listedIDs(client.ActingAs(&user), "/api/search/songs?q=wonder"), song.ID)
	client.ActingAs(&user).GetJSON("/api/search/songs").AssertInvalid("q")
}

func TestAlbumAndArtistSearchesCanLeaveOutWhatIsNotAFavorite(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	artist, otherArtist := client.Create(factories.Artist, named("Moon Duo")), client.Create(factories.Artist, named("Moon Boots"))
	album := client.Create(factories.Album.For("artist", artist), albumNamed("Moon Safari"))
	client.Create(factories.Album.For("artist", otherArtist), albumNamed("Moon Shot"))
	client.Create(factories.Favorite.For("user", user).For("favoriteable", album))
	client.Create(factories.Favorite.For("user", user).For("favoriteable", artist))

	if found := listedIDs(client.ActingAs(&user), "/api/search/albums?q=moon"); len(found) != 2 {
		t.Errorf("found the albums %v", found)
	}
	assertIDs(t, listedIDs(client.ActingAs(&user), "/api/search/albums?q=moon&favorites_only=true"), album.ID)
	assertIDs(t, listedIDs(client.ActingAs(&user), "/api/search/artists?q=moon&favorites_only=true"), artist.ID)
}

func TestAnExcerptLeavesOutAKindWhoseSearchFails(t *testing.T) {
	client, folder := withSearchIndex(t)
	user := client.Create(factories.User)
	client.Create(factories.Song, titled("Moon River"))
	album := client.Create(factories.Album.For("user", user), albumNamed("Moon Safari"))
	corruptSongsIndex(t, folder)

	found := client.ActingAs(&user).GetJSON("/api/search?q=moon").AssertOK().JSON[excerpt]()

	assertIDs(t, idsOf(found.Songs))
	assertIDs(t, idsOf(found.Albums), album.ID)
}

func albumNamed(name string) func(*models.Album) {
	return func(album *models.Album) { album.StoredName = name }
}

func TestASearchGoesOnPastOthersMatches(t *testing.T) {
	for _, engine := range []string{"bleve", "database"} {
		t.Run(engine, func(t *testing.T) {
			client := tests.Plus(tests.New(t, laraveltest.Env(map[string]string{"SEARCH_ENGINE": engine, "SEARCH_INDEX_PATH": t.TempDir()})))
			user, stranger := client.Create(factories.User), client.Create(factories.User)
			for id, owner := range map[string]models.User{"5": user, "4": stranger, "3": stranger, "2": stranger, "1": user} {
				client.Create(factories.Song.State(factories.OwnedBy(owner)), titled("Punk Song"), func(song *models.Song) { song.ID = id })
			}
			checkFirstMatchesOfSearches(t, 2)

			viewer := repositories.Viewer{User: user, IsPlus: true}
			songs, err := repositories.SearchSongs(client.Context(), viewer, "punk", repositories.Window{Offset: 1, Limit: 1})
			if err != nil {
				t.Fatal(err)
			}
			assertIDs(t, keysOf(songs), "1")
		})
	}
}

func checkFirstMatchesOfSearches(t *testing.T, count int) {
	t.Helper()

	previous := repositories.FirstSearchMatches
	repositories.FirstSearchMatches = count
	t.Cleanup(func() { repositories.FirstSearchMatches = previous })
}
