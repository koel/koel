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

	artist := client.Create(factories.Artist.For(user, "user"), named("Punk Band"))
	album := client.Create(factories.Album.For(user, "user").For(artist, "artist"), albumNamed("Punk Album"))
	own := client.Create(factories.Song.State(factories.OwnedBy(user)), titled("Punk Song"))
	hiddenArtist := client.Create(factories.Artist.For(colleague, "user"), named("Punk Duo"))
	hiddenAlbum := client.Create(factories.Album.For(colleague, "user").For(hiddenArtist, "artist"), albumNamed("Punk Single"))
	client.Create(factories.Song.For(hiddenAlbum, "album").For(hiddenArtist, "artist").State(factories.OwnedBy(colleague)), titled("Punk Secret"))
	client.Create(factories.Song.State(factories.OwnedBy(stranger), factories.PublicSong), titled("Punk Elsewhere"))

	podcast := func(podcast *models.Podcast) { podcast.Title = "Punk Talk" }
	subscribed := client.Create(factories.Podcast, podcast)
	client.Create(factories.PodcastSubscription.For(user, "user").For(subscribed, "podcast"))
	client.Create(factories.PodcastSubscription.For(colleague, "user").For(client.Create(factories.Podcast, podcast), "podcast"))

	mine := client.Create(factories.RadioStation.For(user, "user"), station("Punk FM"))
	client.Create(factories.RadioStation.For(colleague, "user"), station("Punk Private"))
	client.Create(factories.RadioStation.For(stranger, "user"), station("Punk Foreign"), publicStation)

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

	artist := client.Create(factories.Artist.For(user, "user"), named("Punk Band"))
	album := client.Create(factories.Album.For(user, "user").For(artist, "artist"), albumNamed("Punk Album"))
	own := client.Create(factories.Song.State(factories.OwnedBy(user)), titled("Punk Song"))
	episode := client.Create(factories.Song, titled("Punk Talk"), episodeOf(client.Create(factories.Podcast).ID))
	foreignArtist := client.Create(factories.Artist.For(stranger, "user"), named("Punk Duo"))
	foreignAlbum := client.Create(factories.Album.For(stranger, "user").For(foreignArtist, "artist"), albumNamed("Punk Single"))
	client.Create(factories.Song.For(foreignAlbum, "album").For(foreignArtist, "artist").State(factories.OwnedBy(stranger)), titled("Punk Elsewhere"))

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
	shared := client.Create(factories.RadioStation.For(owner, "user"), station("Punk FM"), publicStation)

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
	album := client.Create(factories.Album.For(artist, "artist"), albumNamed("Moon Safari"))
	client.Create(factories.Album.For(otherArtist, "artist"), albumNamed("Moon Shot"))
	client.Create(factories.Favorite.For(user, "user").For(album, "favoriteable"))
	client.Create(factories.Favorite.For(user, "user").For(artist, "favoriteable"))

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
	album := client.Create(factories.Album.For(user, "user"), albumNamed("Moon Safari"))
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

func TestASearchFindsWhatCarriesTheUsersTagsByName(t *testing.T) {
	client := tests.New(t)
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	song := client.Create(factories.Song, titled("Alpha"))
	album, artist := client.Create(factories.Album, albumNamed("Bravo")), client.Create(factories.Artist, named("Charlie"))
	subscription := client.Create(factories.PodcastSubscription.For(user, "user"))
	radioStation := client.Create(factories.RadioStation.For(user, "user"), station("Delta"))
	client.Create(factories.Tag.For(user, "user").
		AttachTo("songs", song.ID).
		AttachTo("albums", album.ID).
		AttachTo("artists", artist.ID).
		AttachTo("podcasts", subscription.PodcastID).
		AttachTo("radio_stations", radioStation.ID), func(tag *models.Tag) { tag.Name = "Road Trip" })
	client.Create(factories.Tag.For(stranger, "user").AttachTo("albums", client.Create(factories.Album).ID), func(tag *models.Tag) { tag.Name = "Road Trip" })

	found := client.ActingAs(&user).GetJSON("/api/search?q=road").AssertOK().JSON[excerpt]()

	assertIDs(t, idsOf(found.Songs), song.ID)
	assertIDs(t, idsOf(found.Albums), album.ID)
	assertIDs(t, idsOf(found.Artists), artist.ID)
	assertIDs(t, idsOf(found.Podcasts), subscription.PodcastID)
	assertIDs(t, idsOf(found.RadioStations), radioStation.ID)
}

func TestTaggedSongsComeFirstAndOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	song := client.Create(factories.Song, titled("Chill Out"))
	tagged := client.Create(factories.Song, titled("Alpha"))
	client.Create(factories.Tag.For(user, "user").AttachTo("songs", song.ID, tagged.ID), func(tag *models.Tag) { tag.Name = "Chill" })

	found := client.ActingAs(&user).GetJSON("/api/search?q=chill").AssertOK().JSON[excerpt]()

	assertIDs(t, idsOf(found.Songs), tagged.ID, song.ID)
}

func TestTheSongSearchPutsTaggedSongsFirstAndOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	song := client.Create(factories.Song, titled("Chill Out"))
	tagged := client.Create(factories.Song, titled("Alpha"))
	client.Create(factories.Tag.For(user, "user").AttachTo("songs", song.ID, tagged.ID), func(tag *models.Tag) { tag.Name = "Chill" })

	assertIDs(t, listedIDs(client.ActingAs(&user), "/api/search/songs?q=chill"), tagged.ID, song.ID)
}
