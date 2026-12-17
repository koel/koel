package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/urls"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/audiourls"
	"app/tests"
)

type embedPayload struct {
	Embed struct {
		Playables []struct {
			ID             string `json:"id"`
			EmbedStreamURL string `json:"embed_stream_url"`
		} `json:"playables"`
	} `json:"embed"`
}

func embedOf(client *laraveltest.Client, owner models.User, embeddableType enums.EmbeddableType, id *string) models.Embed {
	return client.Create(factories.Embed.For(owner, "user"), func(embed *models.Embed) {
		embed.EmbeddableType, embed.EmbeddableID = embeddableType, id
	})
}

func encryptedEmbedOptions(client *laraveltest.Client, options object) string {
	return tests.LogIn(client).PostJSON("/api/embed-options", options).AssertOK().JSON[struct {
		Encrypted string `json:"encrypted"`
	}]().Encrypted
}

func embedPath(client *laraveltest.Client, embed models.Embed) string {
	return "/api/embeds/" + embed.ID + "/" + encryptedEmbedOptions(client, object{"theme": "classic", "layout": "full"})
}

func firstStreamPath(t *testing.T, client *laraveltest.Client, embedPath string) string {
	t.Helper()

	stream, err := url.Parse(client.GetJSON(embedPath).AssertOK().JSON[embedPayload]().Embed.Playables[0].EmbedStreamURL)
	if err != nil {
		t.Fatal(err)
	}

	return stream.RequestURI()
}

func TestAUserHasOneEmbedOfEachThing(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	song := client.Create(factories.Song.For(user, "owner"))
	visitor := client.ActingAs(&user)

	for _, input := range []object{
		{"embeddable_type": "playable", "embeddable_id": song.ID},
		{"embeddable_type": "album", "embeddable_id": song.AlbumID},
		{"embeddable_type": "artist", "embeddable_id": song.ArtistID},
		{"embeddable_type": "favorites"},
	} {
		first := visitor.PostJSON("/api/embeds/resolve", input).AssertCreated().
			AssertJSON(input).
			AssertJSON(object{"type": "embeds", "user_id": user.PublicID}).
			JSON[identified]()
		visitor.PostJSON("/api/embeds/resolve", input).AssertOK().AssertJSONPath("id", first.ID)
	}
}

func TestOnlyWhatAUserMayAccessIsEmbedded(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner := client.Create(factories.User)
	colleague := colleagueOf(client, owner, enums.RoleUser)
	guest := colleagueOf(client, owner, enums.RoleGuest)
	public := client.Create(factories.Song.For(owner, "owner"), func(song *models.Song) { song.IsPublic = true })
	private := client.Create(factories.Song.For(owner, "owner"))
	playlist := client.Create(factories.PlaylistOwnedBy(owner))

	resolve := func(user models.User, embeddableType, id string) int {
		return client.ActingAs(&user).
			PostJSON("/api/embeds/resolve", object{"embeddable_type": embeddableType, "embeddable_id": id}).
			Status
	}

	for _, scenario := range []struct {
		user           models.User
		embeddableType string
		id             string
		status         int
	}{
		{colleague, "playable", public.ID, http.StatusCreated},
		{colleague, "playable", private.ID, http.StatusNotFound},
		{colleague, "album", *public.AlbumID, http.StatusCreated},
		{colleague, "album", *private.AlbumID, http.StatusNotFound},
		{colleague, "artist", *private.ArtistID, http.StatusNotFound},
		{colleague, "playlist", playlist.ID, http.StatusForbidden},
		{guest, "playable", public.ID, http.StatusForbidden},
		{guest, "album", *public.AlbumID, http.StatusForbidden},
		{guest, "favorites", "", http.StatusForbidden},
		{owner, "podcast", public.ID, http.StatusUnprocessableEntity},
		{owner, "album", "", http.StatusUnprocessableEntity},
	} {
		if status := resolve(scenario.user, scenario.embeddableType, scenario.id); status != scenario.status {
			t.Errorf("embedding the %s answered %d, not %d", scenario.embeddableType, status, scenario.status)
		}
	}
}

type embeddable struct {
	song            models.Song
	playlist, smart models.Playlist
}

func TestAnEmbedPlaysOnlyWhatItHolds(t *testing.T) {
	for _, scenario := range []struct {
		name           string
		embeddableType enums.EmbeddableType
		id             func(embeddable) *string
	}{
		{"a song", enums.EmbedPlayable, func(held embeddable) *string { return &held.song.ID }},
		{"an album", enums.EmbedAlbum, func(held embeddable) *string { return held.song.AlbumID }},
		{"an artist", enums.EmbedArtist, func(held embeddable) *string { return held.song.ArtistID }},
		{"a playlist", enums.EmbedPlaylist, func(held embeddable) *string { return &held.playlist.ID }},
		{"a smart playlist", enums.EmbedPlaylist, func(held embeddable) *string { return &held.smart.ID }},
		{"favorites", enums.EmbedFavorites, func(embeddable) *string { return nil }},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			client := tests.Plus(tests.New(t))
			owner, other := client.Create(factories.User), client.Create(factories.User)
			artist := client.Create(factories.Artist.For(owner, "user"))
			album := client.Create(factories.Album.For(owner, "user").For(artist, "artist"))
			song := client.Create(factories.Song.For(owner, "owner").For(album, "album").For(artist, "artist"), titled("wanted"))
			client.Create(factories.Song.For(owner, "owner"))
			private := client.Create(factories.Song.For(other, "owner"), titled("wanted"))
			playlist := client.Create(factories.PlaylistOwnedBy(owner))
			addToPlaylist(client, playlist, owner, song, private)
			smart := client.Create(factories.PlaylistOwnedBy(owner), storedRules(titleContainsWanted))
			favorite(client, owner, song)
			favorite(client, owner, private)

			embed := embedOf(client, owner, scenario.embeddableType, scenario.id(embeddable{song, playlist, smart}))

			client.GetJSON(embedPath(client, embed)).AssertOK().
				AssertJSONCount("embed.playables", 1).
				AssertJSONPath("embed.playables.0.id", song.ID)
		})
	}
}

func TestASongInAnEmbedPlaysThroughItsSignedLinkOnly(t *testing.T) {
	client := tests.New(t)
	song := playableSongAt(client, audioFileOf(t, 1000), "audio/mpeg", 10)
	embed := embedOf(client, client.Create(factories.User), enums.EmbedPlayable, &song.ID)
	stream := firstStreamPath(t, client, embedPath(client, embed))

	client.Get(stream).AssertOK().AssertHeader("Content-Type", "audio/mpeg")

	other := client.Create(factories.Song)
	client.Get(strings.Replace(stream, song.ID, other.ID, 1)).AssertForbidden()
}

func TestAnEpisodeInAnEmbeddedPlaylistPlaysThroughItsSignedLink(t *testing.T) {
	client := streamingClient(t)
	fakeEpisodeHost(client)
	subscription := client.Create(factories.PodcastSubscription)
	owner := *subscription.User
	episode := client.Create(factories.Song, episodeOf(subscription.PodcastID), func(song *models.Song) {
		song.Path = "https://cdn.example.com/one.mp3"
	})
	playlist := client.Create(factories.PlaylistOwnedBy(owner))
	addToPlaylist(client, playlist, owner, episode)
	path := embedPath(client, embedOf(client, owner, enums.EmbedPlaylist, &playlist.ID))

	client.GetJSON(path).AssertOK().
		AssertJSONPath("embed.playables.0.type", "episodes").
		AssertJSONPath("embed.playables.0.podcast_title", subscription.Podcast.Title)
	assertBody(t, client.Get(firstStreamPath(t, client, path)).
		AssertOK().
		AssertHeader("Content-Type", "audio/mpeg"), "audio")
}

func TestAnEmbedStopsOnceItsOwnerLosesAccess(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner := client.Create(factories.User)
	colleague := colleagueOf(client, owner, enums.RoleUser)
	song := client.Create(factories.Song.For(owner, "owner"), func(song *models.Song) { song.IsPublic = true })
	path := embedPath(client, embedOf(client, colleague, enums.EmbedPlayable, &song.ID))
	stream := firstStreamPath(t, client, path)

	song.IsPublic = false
	if err := model.Save(client.Context(), &song); err != nil {
		t.Fatal(err)
	}

	client.GetJSON(path).AssertNotFound()
	client.Get(stream).AssertNotFound()
}

func TestAnEmbedStopsOnceItsOwnerBecomesAGuest(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner := client.Create(factories.User)
	colleague := colleagueOf(client, owner, enums.RoleUser)
	song := playableSongAt(client, audioFileOf(t, 1000), "audio/mpeg", 10)
	song.OwnerID, song.IsPublic = &owner.ID, true
	if err := model.Save(client.Context(), &song); err != nil {
		t.Fatal(err)
	}
	path := embedPath(client, embedOf(client, colleague, enums.EmbedPlayable, &song.ID))
	stream := firstStreamPath(t, client, path)

	guestRole, err := repositories.GetRoleByName(client.Context(), enums.RoleGuest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := model.Sync(client.Context(), &colleague, "roles", []int64{guestRole.ID}); err != nil {
		t.Fatal(err)
	}

	client.GetJSON(path).AssertNotFound()
	client.Get(stream).AssertNotFound()
}

func TestAnUnknownEmbedIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.GetJSON(embedPath(client, models.Embed{ID: str.ULID()})).AssertNotFound().AssertJSONPath("message", "Not Found")
}

func TestAnEmbedsThemeIsItsOwnersAndForPlusOnly(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	embed := embedOf(client, owner, enums.EmbedFavorites, nil)
	mine := client.Create(factories.Theme.For(owner, "user"))
	theirs := client.Create(factories.Theme)
	optionsWith := func(client *laraveltest.Client, theme models.Theme) string {
		return "/api/embeds/" + embed.ID + "/" +
			encryptedEmbedOptions(client, object{"theme": theme.ID, "layout": "compact", "preview": true})
	}

	client.GetJSON(optionsWith(client, mine)).AssertOK().
		AssertJSONPath("options", object{"type": "embed-options", "theme": "classic", "layout": "compact", "preview": false}).
		AssertJSONPath("theme", nil)

	client = tests.Plus(client)
	client.GetJSON(optionsWith(client, mine)).AssertOK().
		AssertJSONPath("options", object{"type": "embed-options", "theme": mine.ID, "layout": "compact", "preview": true}).
		AssertJSONPath("theme.id", mine.ID)
	client.GetJSON(optionsWith(client, theirs)).AssertOK().AssertJSONPath("theme", nil)
}

func TestLinksMadeByKoelInPHPKeepTheirOptions(t *testing.T) {
	client := tests.New(t)
	embed := embedOf(client, client.Create(factories.User), enums.EmbedFavorites, nil)

	encrypted, err := crypt.EncryptString(client.Context(), `a:1:{s:6:"layout";s:7:"compact";}`)
	if err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/embeds/"+embed.ID+"/"+encrypted).AssertOK().AssertJSONPath("options.layout", "compact")
}

func encryptedString(t *testing.T, client *laraveltest.Client, plain string) string {
	t.Helper()

	encrypted, err := crypt.EncryptString(client.Context(), plain)
	if err != nil {
		t.Fatal(err)
	}

	return encrypted
}

func TestAnEmbedWithUnreadableOptionsIsRefused(t *testing.T) {
	refuse := func(t *testing.T, client *laraveltest.Client, options string) {
		song := playableSongAt(client, audioFileOf(t, 1000), "audio/mpeg", 10)
		embed := embedOf(client, client.Create(factories.User), enums.EmbedPlayable, &song.ID)

		client.GetJSON("/api/embeds/"+embed.ID+"/"+options).AssertNotFound().AssertJSONPath("message", "Not Found")

		stream, err := urls.TemporarySignedRoute(client.Context(), audiourls.EmbedStreamRoute, time.Hour,
			"embed", embed.ID, "song", song.ID, "options", options)
		if err != nil {
			t.Fatal(err)
		}
		client.Get(stream).AssertNotFound()
	}

	t.Run("not encrypted", func(t *testing.T) {
		refuse(t, tests.New(t), "unreadable")
	})

	for _, stored := range []string{
		`null`, `[]`, `{"preview":null}`, `{"preview":"true"}`, `{"Preview":true}`, `{"layout":"wide"}`,
		`i:1;`, `a:1:{s:7:"preview";i:1;}`,
	} {
		t.Run(stored, func(t *testing.T) {
			client := tests.New(t)

			refuse(t, client, encryptedString(t, client, stored))
		})
	}

	for _, stored := range []string{`{}`, `a:0:{}`} {
		t.Run("not when it is "+stored, func(t *testing.T) {
			client := tests.New(t)
			embed := embedOf(client, client.Create(factories.User), enums.EmbedFavorites, nil)

			client.GetJSON("/api/embeds/"+embed.ID+"/"+encryptedString(t, client, stored)).AssertOK().
				AssertJSONPath("options", object{"type": "embed-options", "theme": "classic", "layout": "full", "preview": false})
		})
	}
}

func TestOnlyUsersMakeEmbedOptions(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/embed-options", object{"theme": "classic", "layout": "full"}).AssertUnauthorized()
}

func TestAnEmbedInPreviewModePlaysThePreview(t *testing.T) {
	client := tests.Plus(streamingClient(t))
	song := playableSongAt(client, audioFileOf(t, 1000), "audio/mpeg", 300)
	owner := client.Create(factories.User)
	song.OwnerID = &owner.ID
	if err := model.Save(client.Context(), &song); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.Transcode.For(&song, "song"), func(transcode *models.Transcode) {
		transcode.IsPreview, transcode.BitRate = true, 64
		transcode.Location, transcode.FileSize = audioFileOf(t, 200), new(int64(200))
	})
	embed := embedOf(client, owner, enums.EmbedPlayable, &song.ID)
	options := encryptedEmbedOptions(client, object{"theme": "classic", "layout": "full", "preview": true})

	client.Get(firstStreamPath(t, client, "/api/embeds/"+embed.ID+"/"+options)).AssertOK().AssertHeader("Content-Length", "200")
}

func TestEmbedsAreMissingWhenTurnedOff(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"EMBED_ENABLED": "false"}))

	tests.LogIn(client).PostJSON("/api/embed-options", object{"theme": "classic", "layout": "full"}).AssertNotFound()
	tests.LogIn(client).PostJSON("/api/embeds/resolve", object{"embeddable_type": "favorites"}).AssertNotFound()
}
