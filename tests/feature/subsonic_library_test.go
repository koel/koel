package feature_test

import (
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/services/library"
	"app/tests"
)

type subsonicNamed struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type subsonicMatches struct {
	Artists []identified `json:"artist"`
	Albums  []identified `json:"album"`
	Songs   []identified `json:"song"`
}

func newSubsonicClient(t *testing.T) subsonicClient {
	client := tests.New(t)

	return subsonicClientOf(client, client.Create(factories.User))
}

func TestArtistsAreIndexedByLetterWithTheAlbumsTheyAppearOn(t *testing.T) {
	client := newSubsonicClient(t)
	beatles, lobos, pac := namedArtist(client.Client, "The Beatles"), namedArtist(client.Client, "Bobby"), namedArtist(client.Client, "2Pac")
	songOn(client.Client, albumBy(client.Client, beatles, "Help!"), beatles)
	songOn(client.Client, albumBy(client.Client, lobos, "Solo"), lobos)
	duets := albumBy(client.Client, pac, "Duets")
	songOn(client.Client, duets, beatles)
	songOn(client.Client, duets, beatles)
	namedArtist(client.Client, "Without Albums")

	type indexes struct {
		LastModified int64 `json:"lastModified"`
		Index        []struct {
			Name   string `json:"name"`
			Artist []struct {
				subsonicNamed
				AlbumCount int `json:"albumCount"`
			} `json:"artist"`
		} `json:"index"`
	}
	answer := answerOf[struct{ Artists, Indexes indexes }](t, client.call("getArtists")).Artists

	if len(answer.Index) != 2 || answer.Index[0].Name != "#" || answer.Index[1].Name != "B" {
		t.Fatalf("got the indexes %+v", answer.Index)
	}
	found := answer.Index[1].Artist
	if len(found) != 2 || found[0].ID != lobos.ID || found[1].ID != beatles.ID || found[1].AlbumCount != 2 {
		t.Errorf("got the artists %+v", found)
	}

	byFolder := answerOf[struct{ Indexes indexes }](t, client.call("getIndexes")).Indexes
	if byFolder.LastModified < beatles.UpdatedAt.UnixMilli() || answer.LastModified != 0 {
		t.Errorf("got the last change %d, and %d by tags", byFolder.LastModified, answer.LastModified)
	}

	client.call("getArtist", "id", beatles.ID).
		AssertJSONPath("subsonic-response.artist.albumCount", 2).
		AssertJSONCount("subsonic-response.artist.album", 2)
}

func TestAnAlbumTellsHowTheUserListensToIt(t *testing.T) {
	client := newSubsonicClient(t)
	artist := namedArtist(client.Client, "Kamelot")
	album := client.Create(factories.Album.For("artist", artist), albumNamed("Epica"), func(album *models.Album) { album.Cover = new("epica.webp") })
	song := songOn(client.Client, album, artist, titled("Center"), lasting(100.4), func(song *models.Song) {
		song.Track, song.Disc, song.Path = new(int64(2)), 1, "/media/center.FLAC"
	})
	songOn(client.Client, album, artist, titled("Encore"), lasting(50.3), func(song *models.Song) { song.Track = new(int64(3)) })
	play(client.Client, client.user, song, 4)
	rate(client.Client, client.user, song, 5)
	favorite(client.Client, client.user, song)

	client.call("getAlbum", "id", album.ID).
		AssertJSONPath("subsonic-response.album.name", "Epica").
		AssertJSONPath("subsonic-response.album.coverArt", album.ID).
		AssertJSONPath("subsonic-response.album.songCount", 2).
		AssertJSONPath("subsonic-response.album.duration", 151).
		AssertJSONPath("subsonic-response.album.isCompilation", false).
		AssertJSONPathWhere("subsonic-response.album.played", func(played string) bool { return played != "" }).
		AssertJSONMissingPath("subsonic-response.album.starred").
		AssertJSONPath("subsonic-response.album.song.0.title", "Center").
		AssertJSONPath("subsonic-response.album.song.0.suffix", "FLAC").
		AssertJSONPath("subsonic-response.album.song.0.track", 2).
		AssertJSONPath("subsonic-response.album.song.0.userRating", 5).
		AssertJSONPath("subsonic-response.album.song.0.albumArtists.0.name", "Kamelot").
		AssertJSONPathWhere("subsonic-response.album.song.0.starred", func(starred string) bool { return starred != "" }).
		AssertJSONMissingPath("subsonic-response.album.song.1.played")
}

func TestAnAlbumLeavesOutTheSongsOfOthersThatArePrivate(t *testing.T) {
	app := tests.Plus(tests.New(t))
	owner := app.Create(factories.User)
	client := subsonicClientOf(app, app.Create(factories.User.State(factories.InOrganizationOf(owner))))
	artist := app.Create(factories.Artist.For("user", owner))
	album := app.Create(factories.Album.For("user", owner).For("artist", artist))
	owned := factories.Song.For("album", album).For("artist", artist).State(factories.OwnedBy(owner))
	shared := app.Create(owned.State(factories.PublicSong), lasting(60))
	private := app.Create(owned, lasting(100))
	playedAt := func(age time.Duration) func(*models.Interaction) {
		return func(interaction *models.Interaction) { interaction.LastPlayedAt = new(app.Now().Add(-age)) }
	}
	app.Create(factories.Interaction.For("user", client.user).For("song", shared), playedAt(48*time.Hour))
	app.Create(factories.Interaction.For("user", client.user).For("song", private), playedAt(time.Hour))
	app.Create(factories.Interaction.For("user", owner).For("song", shared), playedAt(time.Minute))

	for endpoint, path := range map[string]string{"getAlbum": "album", "getAlbumList2": "albumList2.album.0"} {
		client.call(endpoint, "id", album.ID, "type", "newest").
			AssertJSONPath("subsonic-response."+path+".songCount", 1).
			AssertJSONPath("subsonic-response."+path+".duration", 60).
			AssertJSONPathWhere("subsonic-response."+path+".played", func(played string) bool {
				at, err := time.Parse(time.RFC3339, played)

				return err == nil && app.Now().Sub(at) >= 47*time.Hour
			})
	}
	client.call("getAlbum", "id", album.ID).AssertJSONCount("subsonic-response.album.song", 1)
}

func TestDirectoriesAreAlbumsAndArtists(t *testing.T) {
	client := newSubsonicClient(t)
	artist := namedArtist(client.Client, "Kamelot")
	album := albumBy(client.Client, artist, "Epica")
	song := songOn(client.Client, album, artist)

	client.call("getMusicDirectory", "id", artist.ID).
		AssertJSONPath("subsonic-response.directory.child.0.id", album.ID).
		AssertJSONPath("subsonic-response.directory.child.0.isDir", true)
	client.call("getMusicDirectory", "id", album.ID).
		AssertJSONPath("subsonic-response.directory.parent", artist.ID).
		AssertJSONPath("subsonic-response.directory.child.0.id", song.ID)
	assertSubsonicError(t, client.call("getMusicDirectory", "id", song.ID), 70)
}

func TestAlbumListsOrderByWhatTheClientAsks(t *testing.T) {
	client := newSubsonicClient(t)
	create := func(name, artistName string, year int64, age time.Duration) models.Album {
		return client.Create(factories.Album, albumNamed(name), func(album *models.Album) {
			album.ArtistName, album.Year, album.CreatedAt = &artistName, &year, new(client.Now().Add(-age))
		})
	}
	first, second, third := create("A", "Z", 2001, 3*time.Hour), create("B", "X", 2003, time.Hour), create("C", "Y", 2002, 2*time.Hour)
	create(models.UnknownAlbumName, "A", 2002, 0)
	rock := client.Create(factories.Genre)

	for i, album := range []models.Album{third, first} {
		song := client.Create(factories.Song.For("album", album).For("artist", *album.Artist))
		attachGenre(client.Client, song, rock)
		client.Create(factories.Interaction.For("user", client.user).For("song", song), func(interaction *models.Interaction) {
			interaction.PlayCount = int64(i + 1)
			interaction.LastPlayedAt = new(client.Now().Add(-time.Duration(i+1) * time.Hour))
		})
		client.Create(factories.Rating.For("user", client.user).For("rateable", album), func(rating *models.Rating) { rating.Rating = int64(i + 3) })
		client.Create(factories.Favorite.For("user", client.user).For("favoriteable", album), func(favorite *models.Favorite) { favorite.Position = int64(i) })
	}

	for name, test := range map[string]struct {
		parameters []string
		want       []models.Album
	}{
		"newest":               {nil, []models.Album{second, third, first}},
		"frequent":             {nil, []models.Album{first, third}},
		"recent":               {nil, []models.Album{third, first}},
		"highest":              {nil, []models.Album{first, third}},
		"starred":              {nil, []models.Album{third, first}},
		"byYear":               {[]string{"fromYear", "2002", "toYear", "2003"}, []models.Album{third, second}},
		"byGenre":              {[]string{"genre", rock.Name}, []models.Album{first, third}},
		"alphabeticalByName":   {[]string{"size", "2", "offset", "1"}, []models.Album{second, third}},
		"alphabeticalByArtist": {nil, []models.Album{second, third, first}},
	} {
		t.Run(name, func(t *testing.T) {
			parameters := append([]string{"type", name}, test.parameters...)

			byTags := answerOf[struct{ AlbumList2 subsonicMatches }](t, client.call("getAlbumList2", parameters...))
			byFolder := answerOf[struct{ AlbumList subsonicMatches }](t, client.call("getAlbumList", parameters...))

			assertIDs(t, idsOf(byTags.AlbumList2.Albums), keysOf(test.want)...)
			assertIDs(t, idsOf(byFolder.AlbumList.Albums), keysOf(test.want)...)
		})
	}

	descending := answerOf[struct{ AlbumList2 subsonicMatches }](t, client.call("getAlbumList2", "type", "byYear", "fromYear", "2003", "toYear", "2002"))
	assertIDs(t, idsOf(descending.AlbumList2.Albums), second.ID, third.ID)
	client.call("getAlbumList2", "type", "random").AssertJSONCount("subsonic-response.albumList2.album", 2)

	for _, parameters := range [][]string{{}, {"type", "unknown"}, {"type", "byYear", "fromYear", "2000"}, {"type", "byGenre"}, {"type", "newest", "size", "501"}} {
		assertSubsonicError(t, client.call("getAlbumList2", parameters...), 10)
	}
}

func TestABlankSearchPagesThroughTheWholeLibrary(t *testing.T) {
	client := newSubsonicClient(t)
	fillLibrary(client.Client, client.user, 7)
	var found subsonicMatches

	for offset := 0; offset < 9; offset += 3 {
		at := strconv.Itoa(offset)
		page := answerOf[struct{ SearchResult3 subsonicMatches }](t, client.call("search3", "query", `""`,
			"artistCount", "3", "artistOffset", at, "albumCount", "3", "albumOffset", at, "songCount", "3", "songOffset", at)).SearchResult3
		found.Artists = append(found.Artists, page.Artists...)
		found.Albums = append(found.Albums, page.Albums...)
		found.Songs = append(found.Songs, page.Songs...)
	}

	for kind, items := range map[string][]identified{"artists": found.Artists, "albums": found.Albums, "songs": found.Songs} {
		seen := map[string]bool{}
		for _, item := range items {
			seen[item.ID] = true
		}
		if len(items) != 7 || len(seen) != 7 {
			t.Errorf("got %d %s, %d of them different", len(items), kind, len(seen))
		}
	}
}

func TestASearchGivesTheMatchesAfterTheOffset(t *testing.T) {
	client := newSubsonicClient(t)
	artist := namedArtist(client.Client, "Punk Band")
	album := albumBy(client.Client, artist, "Punk Album")
	for range 3 {
		songOn(client.Client, album, artist, titled("Punk Song"))
	}

	first := answerOf[struct{ SearchResult3 subsonicMatches }](t, client.call("search3", "query", "punk", "songCount", "2")).SearchResult3
	rest := answerOf[struct{ SearchResult2 subsonicMatches }](t, client.call("search2", "query", "punk", "songOffset", "2", "artistCount", "0")).SearchResult2

	assertIDs(t, idsOf(first.Artists), artist.ID)
	assertIDs(t, idsOf(rest.Albums), album.ID)
	if len(first.Songs) != 2 || len(rest.Songs) != 1 || len(rest.Artists) != 0 {
		t.Errorf("got %+v, then %+v", first, rest)
	}
}

func TestGenresCountSongsAndAlbums(t *testing.T) {
	client := newSubsonicClient(t)
	punk, rock := client.Create(factories.Genre, genreNamed("Punk Rock")), client.Create(factories.Genre, genreNamed("Rock"))
	artist := namedArtist(client.Client, "Band")
	album := albumBy(client.Client, artist, "Album")
	songs := []models.Song{
		songOn(client.Client, album, artist, titled("A"), releasedIn(1990)),
		songOn(client.Client, album, artist, titled("B"), releasedIn(2000)),
		songOn(client.Client, album, artist, titled("C"), releasedIn(2010)),
	}
	attachGenre(client.Client, songs[0], rock)
	attachGenre(client.Client, songs[1], rock)
	attachGenre(client.Client, songs[2], punk)
	untagged := songOn(client.Client, albumBy(client.Client, artist, "Other"), artist, titled("D"), releasedIn(1990))

	client.call("getGenres").AssertJSONPath("subsonic-response.genres.genre", []map[string]any{
		{"songCount": 1, "albumCount": 1, "value": ""},
		{"songCount": 1, "albumCount": 1, "value": "Punk Rock"},
		{"songCount": 2, "albumCount": 1, "value": "Rock"},
	})

	listed := func(endpoint string, parameters ...string) []string {
		answer := answerOf[struct{ SongsByGenre, RandomSongs subsonicMatches }](t, client.call(endpoint, parameters...))

		return idsOf(append(answer.SongsByGenre.Songs, answer.RandomSongs.Songs...))
	}
	assertIDs(t, listed("getSongsByGenre", "genre", "Rock"), songs[0].ID, songs[1].ID)
	assertIDs(t, listed("getSongsByGenre", "genre", "Rock", "offset", "1"), songs[1].ID)
	assertIDs(t, listed("getSongsByGenre", "genre", "unk"), songs[2].ID)
	assertSubsonicError(t, client.call("getSongsByGenre", "genre", "Jazz"), 70)

	assertIDs(t, listed("getRandomSongs", "genre", "Rock", "fromYear", "1995", "toYear", "2005"), songs[1].ID)
	assertIDs(t, listed("getRandomSongs", "genre", "Jazz"))
	if got := listed("getRandomSongs", "toYear", "1990"); len(got) != 2 || (got[0] != untagged.ID && got[1] != untagged.ID) {
		t.Errorf("got the songs %v", got)
	}
}

func genreNamed(name string) func(*models.Genre) {
	return func(genre *models.Genre) { genre.Name = name }
}

func releasedIn(year int64) func(*models.Song) {
	return func(song *models.Song) { song.Year = &year }
}

func TestLyricsAreFoundByNamesAndByID(t *testing.T) {
	client := newSubsonicClient(t)
	artist := namedArtist(client.Client, "Band")
	album := albumBy(client.Client, artist, "Album")
	song := songOn(client.Client, album, artist, titled("Sung"), func(song *models.Song) { song.StoredLyrics = "[00:01.5]Hello" })
	silent := songOn(client.Client, album, artist, titled("Silent"), func(song *models.Song) { song.StoredLyrics = "" })

	client.call("getLyrics", "artist", "Band", "title", "Sung").AssertJSONPath("subsonic-response.lyrics.value", "[00:01.5]Hello")
	for _, parameters := range [][]string{{}, {"title", "Silent"}, {"artist", "Other", "title", "Sung"}} {
		client.call("getLyrics", parameters...).AssertJSONPath("subsonic-response.lyrics", map[string]any{})
	}

	client.call("getLyricsBySongId", "id", song.ID).
		AssertJSONPath("subsonic-response.lyricsList.structuredLyrics.0.synced", true).
		AssertJSONPath("subsonic-response.lyricsList.structuredLyrics.0.line.0.start", 1500)
	client.call("getLyricsBySongId", "id", silent.ID).AssertJSONCount("subsonic-response.lyricsList.structuredLyrics", 0)
}

func TestSubsonicKeepsOthersPrivateMediaPrivate(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner := client.Create(factories.User)
	stranger := subsonicClientOf(client, client.Create(factories.User.State(factories.InOrganizationOf(owner))))

	artist := client.Create(factories.Artist.For("user", owner), named("Punk Band"))
	album := client.Create(factories.Album.For("user", owner).For("artist", artist), albumNamed("Punk Album"), func(album *models.Album) {
		album.Cover = new("cover.webp")
	})
	song := client.Create(factories.Song.For("album", album).For("artist", artist).State(factories.OwnedBy(owner)), titled("Punk Song"))
	attachGenre(client, song, client.Create(factories.Genre, genreNamed("Punk")))
	playlist := playlistWith(client, owner, song)
	podcast := client.Create(factories.PodcastSubscription.For("user", owner)).PodcastID
	radio := client.Create(factories.RadioStation.For("user", owner))

	for endpoint, ids := range map[string][]string{
		"getAlbum":                   {album.ID},
		"getAlbumInfo2":              {album.ID},
		"getArtist":                  {artist.ID},
		"getArtistInfo":              {artist.ID},
		"getSong":                    {song.ID},
		"getLyricsBySongId":          {song.ID},
		"getMusicDirectory":          {album.ID, artist.ID},
		"deletePodcastChannel":       {podcast},
		"deleteInternetRadioStation": {radio.ID},
	} {
		for _, id := range ids {
			assertSubsonicError(t, stranger.call(endpoint, "id", id), 70)
		}
	}
	for _, id := range []string{album.ID, artist.ID, podcast} {
		assertSubsonicError(t, stranger.call("getCoverArt", "id", id), 70)
	}
	for _, id := range []string{song.ID, album.ID, artist.ID} {
		assertSubsonicError(t, stranger.call("setRating", "id", id, "rating", "5"), 70)
	}
	for _, endpoint := range []string{"getPlaylist", "deletePlaylist", "getCoverArt"} {
		assertSubsonicError(t, stranger.call(endpoint, "id", playlist.ID), 50)
	}
	for _, endpoint := range []string{"stream", "download"} {
		assertSubsonicError(t, stranger.call(endpoint, "id", song.ID), 50)
	}
	assertSubsonicError(t, stranger.call("createPlaylist", "name", "Mine", "songId", song.ID), 10)

	assertSubsonicStatus(t, stranger.call("star", "id", song.ID, "albumId", album.ID, "artistId", artist.ID), "ok")
	assertSubsonicStatus(t, stranger.call("scrobble", "id", song.ID), "ok")
	assertSubsonicStatus(t, stranger.call("savePlayQueue", "id", song.ID, "current", song.ID), "ok")
	client.AssertDatabaseEmpty("favorites").AssertDatabaseEmpty("interactions")
	stranger.call("getPlayQueue").AssertJSONMissingPath("subsonic-response.playQueue")

	for _, query := range []string{"", "punk"} {
		found := answerOf[struct{ SearchResult3 subsonicMatches }](t, stranger.call("search3", "query", query)).SearchResult3
		if len(found.Artists)+len(found.Albums)+len(found.Songs) > 0 {
			t.Errorf("searching for %q found %+v", query, found)
		}
	}
	stranger.call("getArtists").AssertJSONCount("subsonic-response.artists.index", 0)
	stranger.call("getGenres").AssertJSONCount("subsonic-response.genres.genre", 0)
	stranger.call("getSongsByGenre", "genre", "Punk").AssertJSONCount("subsonic-response.songsByGenre.song", 0)
	stranger.call("getLyrics", "title", "Punk Song").AssertJSONPath("subsonic-response.lyrics", map[string]any{})
	stranger.call("getPodcasts", "id", podcast).AssertJSONCount("subsonic-response.podcasts.channel", 0)
	stranger.call("getInternetRadioStations").AssertJSONCount("subsonic-response.internetRadioStations.internetRadioStation", 0)
}

func TestSubsonicListsTakeNoQueryOfTheirOwnPerRecord(t *testing.T) {
	var count atomic.Int64
	client := tests.Plus(tests.New(t, tests.CountQueries(&count)))
	user := adminOf(client)
	subsonic := subsonicClientOf(client, user)
	fill := func(added int) {
		fillLibrary(client, user, added)
		for range added {
			playlistWith(client, user, songOn(client, client.Create(factories.Album), client.Create(factories.Artist)))
			podcast := client.Create(factories.PodcastSubscription.For("user", user)).PodcastID
			client.Create(factories.Song, episodeOf(podcast))
		}
		if err := library.MarkChanged(client.Context()); err != nil {
			t.Fatal(err)
		}
	}

	endpoints := map[string]url.Values{
		"getArtists":    {},
		"getIndexes":    {},
		"getAlbumList2": {"type": {"recent"}, "size": {"100"}},
		"getGenres":     {},
		"search3":       {"query": {""}, "songCount": {"100"}, "albumCount": {"100"}, "artistCount": {"100"}},
		"getPlaylists":  {},
		"getPodcasts":   {},
	}
	measure := func() map[string]int64 {
		queries := map[string]int64{}
		for endpoint, parameters := range endpoints {
			parameters.Set("f", "json")
			parameters.Set("apiKey", subsonic.user.SubsonicAPIKey.Value)

			count.Store(0)
			assertSubsonicStatus(t, client.Get("/rest/"+endpoint+"?"+parameters.Encode()), "ok")
			queries[endpoint] = count.Load()
		}

		return queries
	}

	fill(6)
	few := measure()
	fill(8)
	for endpoint, many := range measure() {
		if many > few[endpoint] {
			t.Errorf("%s took %d queries, then %d with more records", endpoint, few[endpoint], many)
		}
	}
}
