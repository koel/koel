package feature_test

import (
	"encoding/json/jsontext"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/config"
	"app/database/factories"
	"app/enums"
	"app/models"
	"app/tests"
	"app/values"
)

func TestTheOverviewFillsItsListsFromTheUsersListening(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	rock := client.Create(factories.Genre)
	songByAlbumArtist := func() models.Song {
		album := client.Create(factories.Album)

		return songOn(client, album, *album.Artist)
	}
	often, once, never := songByAlbumArtist(), songByAlbumArtist(), songByAlbumArtist()
	attachGenre(client, often, rock)
	attachGenre(client, never, rock)
	play(client, user, often, 9)
	play(client, user, once, 1)
	play(client, client.Create(factories.User), never, 50)
	podcast := client.Create(factories.Podcast)
	client.Create(factories.PodcastSubscription.For(user, "user").For(podcast, "podcast"))
	episodeOf := func(podcast models.Podcast, age time.Duration) models.Song {
		return songOn(client, *often.Album, *often.Artist, func(song *models.Song) {
			song.PodcastID = &podcast.ID
			song.CreatedAt = new(client.Now().Add(-age))
		})
	}
	older, newer := episodeOf(podcast, time.Hour), episodeOf(podcast, time.Minute)
	episodeOf(client.Create(factories.Podcast), 0)
	station := client.Create(factories.RadioStation.For(user, "user"))
	client.Create(factories.RadioStation)

	overview := client.ActingAs(&user).GetJSON("/api/overview").
		AssertOK().
		AssertJSONCount("random_songs", 3).
		AssertJSONCount("recently_added_songs", 3).
		AssertJSONCount("recently_played_songs", 2).
		AssertJSONCount("random_albums", 3).
		AssertJSONCount("random_artists", 3).
		AssertJSONCount("recently_added_albums", 3).
		AssertJSONCount("recently_added_artists", 3).
		JSON[map[string][]identified]()

	assertIDs(t, idsOf(overview["most_played_songs"]), often.ID, once.ID)
	assertIDs(t, idsOf(overview["least_played_songs"]), never.ID, once.ID, often.ID)
	assertIDs(t, idsOf(overview["similar_songs"]), never.ID)
	assertIDs(t, idsOf(overview["most_played_albums"]), *often.AlbumID, *once.AlbumID)
	assertIDs(t, idsOf(overview["most_played_artists"]), often.Album.ArtistID, once.Album.ArtistID)
	assertIDs(t, idsOf(overview["recently_added_episodes"]), newer.ID, older.ID)
	assertIDs(t, idsOf(overview["recently_subscribed_podcasts"]), podcast.ID)
	assertIDs(t, idsOf(overview["recently_added_radio_stations"]), station.ID)
}

func TestWithoutPodcastsAndRadioTheOverviewHasNone(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PODCASTS_ENABLED": "false", "RADIO_ENABLED": "false"}))
	user := client.Create(factories.User)
	podcast := client.Create(factories.Podcast)
	client.Create(factories.PodcastSubscription.For(user, "user").For(podcast, "podcast"))
	client.Create(factories.Song, func(song *models.Song) { song.PodcastID = &podcast.ID })

	client.Create(factories.RadioStation.For(user, "user"))

	client.ActingAs(&user).GetJSON("/api/overview").
		AssertOK().
		AssertJSONPath("recently_added_episodes", []any{}).
		AssertJSONPath("recently_subscribed_podcasts", []any{}).
		AssertJSONPath("recently_added_radio_stations", []any{})
}

func setting(key, value string) func(*models.Setting) {
	return func(setting *models.Setting) { setting.Key, setting.Value.V = key, jsontext.Value(value) }
}

func TestOnlyAnAdminGetsTheSettingsAndTheRolesToAssign(t *testing.T) {
	client := tests.New(t)
	admin := adminOf(client)
	user := client.Create(factories.UserWithRole(enums.RoleUser))
	client.Create(factories.Setting, setting("media_path", `"/music"`))

	client.ActingAs(&admin).GetJSON("/api/data").
		AssertOK().
		AssertJSON(map[string]any{
			"settings":         map[string]any{"media_path": "/music"},
			"assignable_roles": []any{map[string]any{"id": "user", "is_default": true}, map[string]any{"id": "admin", "is_default": false}},
			"media_path_set":   true,
			"current_version":  config.Version,
			"koel_plus":        map[string]any{"active": false, "short_key": nil},
			"current_user":     map[string]any{"id": admin.PublicID, "role": "admin", "is_admin": true},
			"current_theme":    nil,
		})
	client.ActingAs(&user).GetJSON("/api/data").
		AssertOK().
		AssertJSONPath("settings", []any{}).
		AssertJSONPath("assignable_roles", []any{}).
		AssertJSONPath("current_user.is_admin", false).
		AssertJSONPath("queue_state", map[string]any{"type": "queue-states", "songs": []any{}, "current_song": nil, "playback_position": 0})
}

func TestTheInitialDataHoldsTheUsersLibraryPlaylistsAndQueue(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	folder := client.Create(factories.PlaylistFolder.For(user, "user"))
	playlist := client.Create(factories.PlaylistOwnedBy(user).AttachTo("folders", folder))
	songs := client.CreateMany(2, factories.Song, func(song *models.Song) { song.Length = 100 })
	rate(client, user, songs[0], 4)
	client.Create(factories.QueueState.For(user, "user"), func(state *models.QueueState) {
		state.SongIDs.V = []string{songs[1].ID, songs[0].ID}
		state.CurrentSongID = &songs[0].ID
		state.PlaybackPosition = 42
	})

	client.ActingAs(&user).GetJSON("/api/data").
		AssertOK().
		AssertJSON(map[string]any{
			"playlists":        []any{map[string]any{"id": playlist.ID, "folder_id": folder.ID, "owner_id": user.PublicID}},
			"playlist_folders": []any{map[string]any{"id": folder.ID}},
			"song_count":       2,
			"song_length":      200,
			"queue_state": map[string]any{
				"songs":             []any{map[string]any{"id": songs[1].ID, "rating": 0}, map[string]any{"id": songs[0].ID, "rating": 4}},
				"current_song":      map[string]any{"id": songs[0].ID},
				"playback_position": 42,
			},
		})
}

func TestImagesAreServedFromTheStorageURLWhenItIsSet(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"IMAGE_STORAGE_DRIVER": "s3",
		"IMAGE_STORAGE_URL":    "https://images.koel.test/",
		"IMAGE_STORAGE_DIR":    "/covers/",
	}))
	user := client.Create(factories.User)
	client.Create(factories.PlaylistOwnedBy(user), func(playlist *models.Playlist) { playlist.Cover = new("cover.webp") })

	client.ActingAs(&user).GetJSON("/api/playlists").AssertJSONPath("0.cover", "https://images.koel.test/covers/cover.webp")
}

func TestPlusReportsItsLicenseAndTheUsersOwnTheme(t *testing.T) {
	client := tests.Plus(tests.New(t))
	key, err := crypt.EncryptString(client.Context(), `s:9:"AAAA-BBBB";`)
	if err != nil {
		t.Fatal(err)
	}
	client.Create(factories.License, func(license *models.License) {
		license.Key = key
		license.Meta = &values.Lenient[values.LicenseMeta]{V: values.LicenseMeta{CustomerName: "Jane", CustomerEmail: "jane@example.com"}}
	})
	user := client.Create(factories.User)
	theme := client.Create(factories.Theme.For(user, "user"), func(theme *models.Theme) { theme.Name = "Dusk" })
	user.StoredPreferences = &values.Lenient[map[string]jsontext.Value]{V: map[string]jsontext.Value{"theme": jsontext.Value(`"` + theme.ID + `"`)}}
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).GetJSON("/api/data").
		AssertOK().
		AssertJSON(map[string]any{
			"koel_plus":     map[string]any{"active": true, "short_key": "****-BBBB", "customer_name": "Jane", "customer_email": "jane@example.com"},
			"current_theme": map[string]any{"type": "themes", "id": theme.ID, "name": "Dusk", "is_custom": true},
		})
}
