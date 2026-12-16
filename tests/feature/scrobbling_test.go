package feature_test

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json/jsontext"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/values"
)

const (
	lastFMURL       = "https://ws.audioscrobbler.com/2.0/"
	listenBrainzURL = "*/1/submit-listens"
)

func newScrobblingClient(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()

	client := tests.New(t, laraveltest.Env(map[string]string{"LASTFM_API_KEY": "key", "LASTFM_API_SECRET": "secret"}))

	return client, httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{}))
}

func userWithSecrets(t *testing.T, client *laraveltest.Client, secrets map[string]string) models.User {
	t.Helper()

	stored := map[string]jsontext.Value{}
	for key, secret := range secrets {
		encrypted, err := crypt.EncryptString(client.Context(), secret)
		if err != nil {
			t.Fatal(err)
		}
		stored[key] = jsontext.Value(`"` + encrypted + `"`)
	}

	return client.Create(factories.User, func(user *models.User) {
		user.StoredPreferences = &values.Lenient[map[string]jsontext.Value]{V: stored}
	})
}

func kamelotSong(client *laraveltest.Client, states ...func(*models.Song)) models.Song {
	artist := client.Create(factories.Artist, named("Kamelot"), func(artist *models.Artist) { artist.MBID = new("artist-mbid") })
	album := client.Create(factories.Album.For(artist, "artist"), albumNamed("Epica"))

	return client.Create(factories.Song.For(album, "album").For(artist, "artist"), append([]func(*models.Song){
		titled("Center of the Universe"),
		func(song *models.Song) {
			song.ArtistName, song.Length, song.Track, song.MBID = new("Kamelot"), 326.5, new(int64(2)), new("recording-mbid")
		},
	}, states...)...)
}

func sentToLastFM(method string, want map[string]string) func(*httpclienttest.Request) bool {
	return func(request *httpclienttest.Request) bool {
		data := request.Data()
		for name, value := range want {
			if data[name] != value {
				return false
			}
		}

		return request.URL == lastFMURL && data["method"] == method
	}
}

func TestAScrobbleGoesToEveryConnectedService(t *testing.T) {
	client, service := newScrobblingClient(t)
	user := userWithSecrets(t, client, map[string]string{"lastfm_session_key": "session", "listenbrainz_token": "token"})
	song := kamelotSong(client)

	client.ActingAs(&user).PostJSON("/api/songs/"+song.ID+"/scrobble", map[string]any{"timestamp": 1700000000}).AssertNoContent()

	service.AssertSent(sentToLastFM("track.scrobble", map[string]string{
		"artist": "Kamelot", "track": "Center of the Universe", "album": "Epica", "sk": "session", "timestamp": "1700000000",
	}))
	service.AssertSent(func(request *httpclienttest.Request) bool {
		return strings.HasSuffix(request.URL, "/1/submit-listens") &&
			request.HasHeader("Authorization", "Token token") &&
			string(request.Body) == `{"listen_type":"single","payload":[{"listened_at":1700000000,"track_metadata":{`+
				`"artist_name":"Kamelot","track_name":"Center of the Universe","release_name":"Epica","additional_info":{`+
				`"duration_ms":326500,"tracknumber":2,"recording_mbid":"recording-mbid","artist_mbids":["artist-mbid"],`+
				`"media_player":"Koel","submission_client":"Koel"}}}]}`
	})
}

func TestStartingToPlayASongUpdatesWhatIsPlayingNow(t *testing.T) {
	client, service := newScrobblingClient(t)
	user := userWithSecrets(t, client, map[string]string{"lastfm_session_key": "session", "listenbrainz_token": "token"})
	unknownAlbum := client.Create(factories.Album, albumNamed(models.UnknownAlbumName))
	song := kamelotSong(client, func(song *models.Song) { song.AlbumID = &unknownAlbum.ID })

	client.ActingAs(&user).PostJSON("/api/interaction/play", map[string]any{"song": song.ID}).AssertCreated()

	service.AssertSent(func(request *httpclienttest.Request) bool {
		_, hasAlbum := request.Data()["album"]

		return !hasAlbum && sentToLastFM("track.updateNowPlaying", map[string]string{"duration": "326.5"})(request)
	})
	service.AssertSent(func(request *httpclienttest.Request) bool {
		body := string(request.Body)

		return strings.Contains(body, `"playing_now"`) && !strings.Contains(body, "listened_at") && !strings.Contains(body, "release_name")
	})
}

func TestPlaysWithoutAKnownArtistOrAConnectedServiceAreNotSent(t *testing.T) {
	client, service := newScrobblingClient(t)
	connected := userWithSecrets(t, client, map[string]string{"listenbrainz_token": "token"})
	unconnected := client.Create(factories.User)
	unknownArtist := client.Create(factories.Artist, named(models.UnknownArtistName))

	for songID, user := range map[string]models.User{
		client.Create(factories.Song.For(unknownArtist, "artist")).ID: connected,
		kamelotSong(client).ID: unconnected,
	} {
		client.ActingAs(&user).PostJSON("/api/interaction/play", map[string]any{"song": songID}).AssertCreated()
		client.ActingAs(&user).PostJSON("/api/songs/"+songID+"/scrobble", map[string]any{"timestamp": 1}).AssertNoContent()
	}

	service.AssertNothingSent()
}

func TestAFailingServiceKeepsTheOtherOneGoing(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LASTFM_API_KEY": "key", "LASTFM_API_SECRET": "secret"}))
	service := httpclienttest.New(client).
		Respond(lastFMURL, httpclienttest.Status(500)).
		Respond(listenBrainzURL, httpclienttest.JSON(map[string]any{}))
	user := userWithSecrets(t, client, map[string]string{"lastfm_session_key": "session", "listenbrainz_token": "token"})

	client.ActingAs(&user).
		PostJSON("/api/songs/"+kamelotSong(client).ID+"/scrobble", map[string]any{"timestamp": 1}).
		AssertNoContent()

	service.AssertSent(func(request *httpclienttest.Request) bool { return strings.HasSuffix(request.URL, "/1/submit-listens") })
}

func TestFavoriteSongsAreLovedOnLastFMWithASignedRequest(t *testing.T) {
	client, service := newScrobblingClient(t)
	user := userWithSecrets(t, client, map[string]string{"lastfm_session_key": "session"})
	song := kamelotSong(client)
	toggle := map[string]any{"type": "playable", "id": song.ID}

	client.ActingAs(&user).PostJSON("/api/favorites/toggle", toggle).AssertCreated()

	signature := md5.Sum([]byte("api_keykeyartistKamelotmethodtrack.lovesksessiontrackCenter of the Universesecret"))
	service.AssertSent(sentToLastFM("track.love", map[string]string{"api_sig": hex.EncodeToString(signature[:])}))

	client.ActingAs(&user).PostJSON("/api/favorites/toggle", toggle).AssertNoContent()
	service.AssertSent(sentToLastFM("track.unlove", map[string]string{"track": "Center of the Universe"}))
}

func storedPreferences(t *testing.T, client *laraveltest.Client, user models.User) values.UserPreferences {
	t.Helper()

	fresh, err := model.Fresh(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}

	return fresh.Preferences(128)
}

func TestLastFMConnectsWithAStateThatWorksOnce(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LASTFM_API_KEY": "key", "LASTFM_API_SECRET": "secret"}))
	httpclienttest.New(client).
		Respond("https://ws.audioscrobbler.com/*", httpclienttest.JSON(map[string]any{"session": map[string]any{"key": "session-key"}}))
	user := client.Create(factories.User, prefer("repeat_mode", `"REPEAT_ALL"`))

	answer := client.ActingAs(&user).GetJSON("/api/lastfm/authorization-url").AssertOK().JSON[map[string]string]()
	authorization, err := url.Parse(answer["url"])
	if err != nil {
		t.Fatal(err)
	}
	callback, err := url.Parse(authorization.Query().Get("cb"))
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/lastfm/callback?token=token&state=" + callback.Query().Get("state")).AssertOK()
	preferences := storedPreferences(t, client, user)
	if key, err := crypt.DecryptString(client.Context(), *preferences.LastFMSessionKey); key != "session-key" || err != nil {
		t.Errorf("the stored session key is %q, with the error %v", key, err)
	}
	if preferences.RepeatMode != "REPEAT_ALL" {
		t.Error("connecting changed the user's other preferences")
	}

	client.Get("/lastfm/callback?token=token&state=" + callback.Query().Get("state")).AssertForbidden()

	client.ActingAs(&user).DeleteJSON("/api/lastfm/disconnect", nil).AssertNoContent()
	if storedPreferences(t, client, user).LastFMSessionKey != nil {
		t.Error("the session key is still stored")
	}
}

func TestLastFMNeedsCredentialsToConnect(t *testing.T) {
	client := tests.LogIn(tests.New(t))

	client.GetJSON("/api/lastfm/authorization-url").
		AssertStatus(501).
		AssertJSONPath("message", "Koel is not configured to use with Last.fm yet.")
}

func TestListenBrainzTokensAreKeptOnlyWhenTheyWork(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	httpclienttest.New(client).Respond("*/1/validate-token", httpclienttest.NewSequence(
		httpclienttest.JSON(map[string]any{"valid": false}),
		httpclienttest.FailedConnection(),
		httpclienttest.JSON(map[string]any{"valid": true}),
	))

	for range 2 {
		client.ActingAs(&user).PostJSON("/api/listenbrainz/token", map[string]any{"token": "bad"}).
			AssertInvalidMessage("token", "Invalid ListenBrainz token.")
	}

	client.ActingAs(&user).PostJSON("/api/listenbrainz/token", map[string]any{"token": "good"}).AssertNoContent()
	if storedPreferences(t, client, user).ListenBrainzToken == nil {
		t.Error("the working token isn't stored")
	}

	client.ActingAs(&user).DeleteJSON("/api/listenbrainz/token", nil).AssertNoContent()
	if storedPreferences(t, client, user).ListenBrainzToken != nil {
		t.Error("the token is still stored")
	}
}
