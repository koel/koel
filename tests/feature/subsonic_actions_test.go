package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/tests"
)

func TestStarsAreFavoritesOfEveryType(t *testing.T) {
	client := newSubsonicClient(t)
	artist := namedArtist(client.Client, "Band")
	album := albumBy(client.Client, artist, "Album")
	first, second := songOn(client.Client, album, artist), songOn(client.Client, album, artist)

	assertSubsonicStatus(t, client.call("star", "id", first.ID, "id", second.ID, "id", "unknown", "albumId", album.ID, "artistId", artist.ID), "ok")
	for _, list := range []string{"starred", "starred2"} {
		client.call("get"+strings.ToUpper(list[:1])+list[1:]).
			AssertJSONCount("subsonic-response."+list+".song", 2).
			AssertJSONPath("subsonic-response."+list+".album.0.id", album.ID).
			AssertJSONPath("subsonic-response."+list+".artist.0.id", artist.ID)
	}

	assertSubsonicStatus(t, client.call("unstar", "id", first.ID, "albumId", album.ID, "artistId", artist.ID), "ok")
	assertIDs(t, favoriteIDsOf(t, client.Client, client.user), second.ID)
}

func TestARatingOfZeroIsClearedInSubsonic(t *testing.T) {
	client := newSubsonicClient(t)
	song := client.Create(factories.Song)

	for _, id := range []string{song.ID, *song.AlbumID, *song.ArtistID} {
		assertSubsonicStatus(t, client.call("setRating", "id", id, "rating", "4"), "ok")
	}
	client.AssertDatabaseCount("ratings", 3)

	assertSubsonicStatus(t, client.call("setRating", "id", song.ID, "rating", "0"), "ok")
	client.AssertDatabaseMissing("ratings", db.Values{"rateable_id": song.ID, "rating": 4})
	assertSubsonicError(t, client.call("setRating", "id", song.ID, "rating", "6"), 10)
}

func TestScrobblesCountPlaysAndKeepTheTimeOfEach(t *testing.T) {
	app, service := newScrobblingClient(t)
	client := subsonicClientOf(app, userWithSecrets(t, app, map[string]string{"lastfm_session_key": "session"}))
	first, second := kamelotSong(app), kamelotSong(app, titled("Forever"))

	assertSubsonicStatus(t, client.call("scrobble", "id", first.ID, "id", second.ID, "time", "1700000000000", "time", "1700000300000"), "ok")

	for song, time := range map[string]string{first.ID: "1700000000", second.ID: "1700000300"} {
		app.AssertDatabaseHas("interactions", db.Values{"user_id": client.user.ID, "song_id": song, "play_count": 1})
		service.AssertSent(sentToLastFM("track.scrobble", map[string]string{"timestamp": time}))
	}
	service.AssertNotSent(sentToLastFM("track.updateNowPlaying", nil))
}

func TestAnAnnouncedPlayIsNotCounted(t *testing.T) {
	app, service := newScrobblingClient(t)
	client := subsonicClientOf(app, userWithSecrets(t, app, map[string]string{"lastfm_session_key": "session"}))

	assertSubsonicStatus(t, client.call("scrobble", "id", kamelotSong(app).ID, "submission", "false"), "ok")

	app.AssertDatabaseEmpty("interactions")
	service.AssertSent(sentToLastFM("track.updateNowPlaying", nil))
}

func TestThePlayQueueGoesFromOneClientToAnother(t *testing.T) {
	client := newSubsonicClient(t)
	songs := client.CreateMany(3, factories.Song)
	assertSubsonicStatus(t, client.call("getPlayQueue"), "ok")

	assertSubsonicStatus(t, client.call("savePlayQueue",
		"id", songs[2].ID, "id", songs[0].ID, "current", songs[0].ID, "position", "61500", "c", "Feishin"), "ok")

	saved := client.call("getPlayQueue").
		AssertJSONPath("subsonic-response.playQueue.username", client.user.Email).
		AssertJSONPath("subsonic-response.playQueue.current", songs[0].ID).
		AssertJSONPath("subsonic-response.playQueue.position", 61000).
		AssertJSONPath("subsonic-response.playQueue.changedBy", "Feishin").
		AssertJSONPathWhere("subsonic-response.playQueue.changed", func(changed string) bool {
			_, err := time.Parse(time.RFC3339, changed)

			return err == nil
		})
	assertIDs(t, idsOf(answerOf[struct{ PlayQueue struct{ Entry []identified } }](t, saved).PlayQueue.Entry), songs[2].ID, songs[0].ID)

	client.call("savePlayQueue", "id", songs[1].ID)
	client.call("getPlayQueue").
		AssertJSONPath("subsonic-response.playQueue.current", songs[1].ID).
		AssertJSONPath("subsonic-response.playQueue.position", 0).
		AssertJSONPath("subsonic-response.playQueue.changedBy", "koel")
}

func (client subsonicClient) songsIn(t *testing.T, playlistID string) []string {
	t.Helper()

	return idsOf(answerOf[struct{ Playlist struct{ Entry []identified } }](t, client.call("getPlaylist", "id", playlistID)).Playlist.Entry)
}

func TestAPlaylistIsMadeChangedAndDeleted(t *testing.T) {
	client := newSubsonicClient(t)
	a, b, c := client.Create(factories.Song), client.Create(factories.Song), client.Create(factories.Song)

	id := answerOf[struct{ Playlist identified }](t, client.call("createPlaylist", "name", "Mine", "songId", b.ID, "songId", a.ID)).Playlist.ID
	assertIDs(t, client.songsIn(t, id), b.ID, a.ID)

	assertSubsonicStatus(t, client.call("updatePlaylist", "playlistId", id, "name", "Ours", "comment", "Best of",
		"songIndexToRemove", "0", "songIndexToRemove", "9", "songIdToAdd", c.ID, "songIdToAdd", b.ID), "ok")
	assertIDs(t, client.songsIn(t, id), a.ID, c.ID, b.ID)
	client.call("getPlaylists").
		AssertJSONPath("subsonic-response.playlists.playlist.0.name", "Ours").
		AssertJSONPath("subsonic-response.playlists.playlist.0.comment", "Best of").
		AssertJSONPath("subsonic-response.playlists.playlist.0.owner", client.user.Email).
		AssertJSONPath("subsonic-response.playlists.playlist.0.songCount", 3)

	assertSubsonicStatus(t, client.call("createPlaylist", "playlistId", id, "songId", c.ID), "ok")
	assertIDs(t, client.songsIn(t, id), c.ID)

	assertSubsonicStatus(t, client.call("deletePlaylist", "id", id), "ok")
	assertSubsonicError(t, client.call("getPlaylist", "id", id), 70)
	assertSubsonicError(t, client.call("createPlaylist", "songId", a.ID), 10)
}

func TestABlankCommentClearsTheDescriptionOfAPlaylist(t *testing.T) {
	client := newSubsonicClient(t)

	for name, update := range map[string]func(playlistID string) *webtest.Response{
		"in the query": func(playlistID string) *webtest.Response {
			return client.call("updatePlaylist", "playlistId", playlistID, "comment", "", "name", "")
		},
		"in a form": func(playlistID string) *webtest.Response {
			return client.Post("/rest/updatePlaylist", url.Values{
				"f": {"json"}, "apiKey": {client.user.SubsonicAPIKey.Value}, "playlistId": {playlistID}, "comment": {""}, "name": {""},
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			playlist := client.Create(factories.PlaylistOwnedBy(client.user), func(playlist *models.Playlist) { playlist.Description = "Best of" })

			assertSubsonicStatus(t, client.call("updatePlaylist", "playlistId", playlist.ID), "ok")
			client.AssertDatabaseHas("playlists", db.Values{"id": playlist.ID, "description": "Best of"})

			assertSubsonicStatus(t, update(playlist.ID), "ok")
			client.AssertDatabaseHas("playlists", db.Values{"id": playlist.ID, "name": playlist.Name, "description": ""})
		})
	}
}

func TestACollaboratorChangesOnlyTheSongsOfAPlaylist(t *testing.T) {
	app := tests.Plus(tests.New(t))
	owner := app.Create(factories.User)
	client := subsonicClientOf(app, app.Create(factories.User.State(factories.InOrganizationOf(owner))))
	playlist := app.Create(sharedPlaylist(owner, client.user))
	song := app.Create(factories.Song.State(factories.OwnedBy(client.user)))

	assertSubsonicStatus(t, client.call("updatePlaylist", "playlistId", playlist.ID, "songIdToAdd", song.ID), "ok")
	assertIDs(t, client.songsIn(t, playlist.ID), song.ID)
	assertSubsonicError(t, client.call("updatePlaylist", "playlistId", playlist.ID, "comment", "Mine now"), 50)
	assertSubsonicError(t, client.call("updatePlaylist", "playlistId", playlist.ID, "comment", ""), 50)
	assertSubsonicError(t, client.call("createPlaylist", "playlistId", playlist.ID, "songId", song.ID), 50)
	assertSubsonicError(t, client.call("deletePlaylist", "id", playlist.ID), 50)
}

func TestTheOtherMembersHearOfReplacedSongs(t *testing.T) {
	app := tests.New(t, tests.WithLiveEvents)
	owner, collaborator := userWithSecrets(t, app, nil), app.Create(factories.User)
	playlist := app.Create(sharedPlaylist(owner, collaborator))

	assertSubsonicStatus(t, subsonicClientOf(app, owner).call("createPlaylist", "playlistId", playlist.ID, "songId", app.Create(factories.Song).ID), "ok")

	told := tests.EventsNamed(t, app, "playlist.content_changed")
	if len(told) != 1 || *told[0].UserID != collaborator.ID {
		t.Errorf("told %+v", told)
	}
}

func TestTheSongsOfASmartPlaylistCannotBeChanged(t *testing.T) {
	client := newSubsonicClient(t)
	wanted := client.Create(factories.Song, titled("wanted"), lasting(60))
	client.Create(factories.Song, titled("other"))
	playlist := client.Create(factories.PlaylistOwnedBy(client.user), storedRules(titleContainsWanted))

	assertIDs(t, client.songsIn(t, playlist.ID), wanted.ID)
	client.call("getPlaylists").
		AssertJSONPath("subsonic-response.playlists.playlist.0.songCount", 1).
		AssertJSONPath("subsonic-response.playlists.playlist.0.duration", 60)
	assertSubsonicError(t, client.call("updatePlaylist", "playlistId", playlist.ID, "name", "New", "songIdToAdd", wanted.ID), 0)
	client.AssertDatabaseHas("playlists", db.Values{"id": playlist.ID, "name": playlist.Name})
	assertSubsonicError(t, client.call("createPlaylist", "playlistId", playlist.ID, "songId", wanted.ID), 0)
}

func TestPodcastsAreSubscribedToRefreshedAndLeft(t *testing.T) {
	app := tests.New(t)
	httpclienttest.New(app).Respond(podcastFeedURL, httpclienttest.NewSequence(podcastFeed("one")).WhenEmpty(podcastFeed("one", "two")))
	client := subsonicClientOf(app, app.Create(factories.User))

	assertSubsonicStatus(t, client.call("createPodcastChannel", "url", podcastFeedURL), "ok")
	assertSubsonicStatus(t, client.call("refreshPodcasts"), "ok")

	channel := answerOf[struct {
		Podcasts struct{ Channel []identified }
	}](t, client.call("getPodcasts")).Podcasts.Channel[0].ID
	client.call("getPodcasts", "id", channel).
		AssertJSONPath("subsonic-response.podcasts.channel.0.status", "completed").
		AssertJSONCount("subsonic-response.podcasts.channel.0.episode", 2).
		AssertJSONPath("subsonic-response.podcasts.channel.0.episode.0.channelId", channel).
		AssertJSONPath("subsonic-response.podcasts.channel.0.episode.0.suffix", "mp3")
	client.call("getPodcasts", "includeEpisodes", "false").AssertJSONMissingPath("subsonic-response.podcasts.channel.0.episode")
	client.call("getNewestPodcasts", "count", "1").AssertJSONCount("subsonic-response.newestPodcasts.episode", 1)

	assertSubsonicStatus(t, client.call("deletePodcastChannel", "id", channel), "ok")
	app.AssertDatabaseEmpty("podcasts")
}

func TestRadioStationsAreManagedByTheirOwner(t *testing.T) {
	app := radioClient(t, audioOf(""))
	client := subsonicClientOf(app, app.Create(factories.User))
	other := app.Create(factories.RadioStation.For(colleagueOf(app, client.user, enums.RoleUser), "user"), publicStation)

	assertSubsonicStatus(t, client.call("createInternetRadioStation", "streamUrl", liveURL, "name", "Jazz FM", "homepageUrl", "https://example.com"), "ok")
	found := answerOf[struct {
		InternetRadioStations struct{ InternetRadioStation []subsonicNamed }
	}](t, client.call("getInternetRadioStations")).InternetRadioStations.InternetRadioStation
	if len(found) != 2 {
		t.Fatalf("got the stations %+v", found)
	}

	var own string
	for _, station := range found {
		if station.ID != other.ID {
			own = station.ID
		}
	}
	assertSubsonicStatus(t, client.call("updateInternetRadioStation", "id", own, "streamUrl", liveURL, "name", "Blues FM"), "ok")
	app.AssertDatabaseHas("radio_stations", db.Values{"id": own, "name": "Blues FM", "homepage_url": "https://example.com"})

	assertSubsonicError(t, client.call("createInternetRadioStation", "streamUrl", liveURL, "name", "Again"), 10)
	assertSubsonicError(t, client.call("updateInternetRadioStation", "id", other.ID, "streamUrl", liveURL+"/2", "name", "Mine"), 50)
	assertSubsonicError(t, client.call("deleteInternetRadioStation", "id", other.ID), 50)
	assertSubsonicStatus(t, client.call("deleteInternetRadioStation", "id", own), "ok")
}

func TestAStationsHomepageIsAlwaysALinkToAWebsite(t *testing.T) {
	app := radioClient(t, audioOf(""))
	client := subsonicClientOf(app, app.Create(factories.User))
	create := func(homepage string) *webtest.Response {
		return client.call("createInternetRadioStation", "streamUrl", liveURL+"?"+url.QueryEscape(homepage), "name", "FM", "homepageUrl", homepage)
	}

	for homepage, stored := range map[string]string{
		"HTTPS://example.com":       "HTTPS://example.com",
		"example.com":               "http://example.com",
		"example.com:8000/live":     "http://example.com:8000/live",
		"//example.com":             "http://example.com",
		"My station":                "http://My station",
		"javascript:1/alert(1)":     "http://javascript:1/alert(1)",
		"java\tscript:alert(1)":     "http://java\tscript:alert(1)",
		"\x01javascript:alert(1)//": "http://\x01javascript:alert(1)//",
	} {
		assertSubsonicStatus(t, create(homepage), "ok")
		app.AssertDatabaseHas("radio_stations", db.Values{"homepage_url": stored})
	}

	for _, homepage := range []string{"javascript:alert(1)", "JavaScript://example.com/%0aalert(1)", "data:text/html,x", "ftp://example.com"} {
		assertSubsonicError(t, create(homepage), 10)
	}
}

func TestUsersAreShownToThemselvesAndTheirManagers(t *testing.T) {
	app := tests.New(t)
	boss := subsonicClientOf(app, adminOf(app))
	member := subsonicClientOf(app, colleagueOf(app, boss.user, enums.RoleUser))
	stranger := app.Create(factories.User)

	boss.call("getUser", "username", member.user.Email).
		AssertJSONPath("subsonic-response.user.username", member.user.Email).
		AssertJSONPath("subsonic-response.user.adminRole", false)
	member.call("getUser", "username", member.user.Email).AssertJSONPath("subsonic-response.user.streamRole", true)
	assertSubsonicError(t, member.call("getUser", "username", boss.user.Email), 50)
	assertSubsonicError(t, boss.call("getUser", "username", stranger.Email), 70)
}

func TestSubsonicStreamsTheRangeAsked(t *testing.T) {
	app := streamingClient(t)
	client := subsonicClientOf(app, app.Create(factories.User))
	song := playableSongAt(app, audioFileOf(t, 1000), "audio/mpeg", 120)
	path := "?apiKey=" + client.user.SubsonicAPIKey.Value + "&id=" + song.ID

	app.Get("/rest/stream.view"+path).
		AssertOK().
		AssertHeader("Content-Type", "audio/mpeg").
		AssertHeader("Content-Length", "1000").
		AssertHeader("Accept-Ranges", "bytes")
	app.WithHeader("Range", "bytes=10-19").Get("/rest/stream"+path+"&timeOffset=30&estimateContentLength=true").
		AssertStatus(http.StatusPartialContent).
		AssertHeader("Content-Range", "bytes 10-19/1000").
		AssertHeader("Content-Length", "10")
	app.Get("/rest/download"+path).AssertOK().AssertHeaderContains("Content-Disposition", "song.mp3")
	assertSubsonicError(t, client.call("stream", "id", "unknown"), 70)
}

func TestSubsonicTranscodesToTheBitRateAskedUnlessTheOriginalIsWanted(t *testing.T) {
	requireFFmpeg(t)
	app := streamingClient(t)
	client := subsonicClientOf(app, app.Create(factories.User))
	song := flacSong(t, app)

	client.call("stream", "id", song.ID, "maxBitRate", "128").AssertOK().AssertHeaderContains("Content-Type", "audio/m4a")
	client.call("stream", "id", song.ID, "maxBitRate", "128", "format", "raw").AssertOK().AssertHeaderContains("Content-Type", "audio/flac")
}

func TestDownloadsCanBeTurnedOffForSubsonic(t *testing.T) {
	app := streamingClient(t, map[string]string{"ALLOW_DOWNLOAD": "false"})
	client := subsonicClientOf(app, app.Create(factories.User))

	assertSubsonicError(t, client.call("download", "id", app.Create(factories.Song).ID), 50)
}

func TestCoversComeFromWhatTheyBelongTo(t *testing.T) {
	app := newImageClient(t)
	client := subsonicClientOf(app, app.Create(factories.User))
	if err := app.Disk("images").Put(app.Context(), "epica.webp", []byte("cover")); err != nil {
		t.Fatal(err)
	}
	artist := namedArtist(app, "Kamelot")
	covered := app.Create(factories.Album.For(artist, "artist"), func(album *models.Album) { album.Cover = new("epica.webp") })
	songOn(app, covered, artist)
	bare := app.Create(factories.Album, func(album *models.Album) { album.Cover = nil })
	podcast := app.Create(factories.Podcast, func(podcast *models.Podcast) { podcast.Image = "https://example.com/show.png" })
	app.Create(factories.PodcastSubscription.For(client.user, "user").For(podcast, "podcast"))
	playlist := app.Create(factories.PlaylistOwnedBy(client.user))

	for _, id := range []string{covered.ID, artist.ID} {
		assertBody(t, client.call("getCoverArt", "id", id).AssertOK().AssertHeader("Content-Type", "image/webp"), "cover")
	}
	for _, id := range []string{bare.ID, playlist.ID} {
		client.call("getCoverArt", "id", id).AssertOK().AssertHeader("Content-Type", "image/png")
	}
	app.WithoutRedirects().Get("/rest/getCoverArt?apiKey=" + client.user.SubsonicAPIKey.Value + "&id=" + podcast.ID).AssertRedirect(podcast.Image)
	assertSubsonicError(t, client.call("getCoverArt", "id", "unknown"), 70)
}

func TestAnAvatarIsTheOneTheUserUploaded(t *testing.T) {
	app := newImageClient(t)
	client := subsonicClientOf(app, app.Create(factories.User))
	if err := app.Disk("images").Put(app.Context(), "me.webp", []byte("avatar")); err != nil {
		t.Fatal(err)
	}
	colleague := colleagueOf(app, client.user, enums.RoleUser, func(user *models.User) { user.AvatarFile = new("me.webp") })
	stranger := app.Create(factories.User, func(user *models.User) { user.AvatarFile = new("me.webp") })

	assertBody(t, client.call("getAvatar", "username", colleague.Email).AssertOK(), "avatar")
	assertSubsonicError(t, client.call("getAvatar", "username", client.user.Email), 70)
	assertSubsonicError(t, client.call("getAvatar", "username", stranger.Email), 70)
}
