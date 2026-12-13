package feature_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/process"
	"go.laravel.com/processtest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/tests"
)

func broadcastingClient(t *testing.T) *laraveltest.Client {
	return streamingClient(t, map[string]string{"FFMPEG_PATH": "/bin/sh"})
}

// playOnce makes ffmpeg give audio for the first song only, which ends the station after the loop that follows.
func playOnce(client *laraveltest.Client) *processtest.Fake {
	return processtest.New(client).
		Respond("*libmp3lame*", processtest.NewSequence(processtest.Result{Output: "audio\n"}).WhenEmpty(processtest.Result{ExitCode: 1})).
		PreventStrayProcesses()
}

func inputsOf(processes *processtest.Fake) []string {
	var inputs []string
	for _, command := range processes.Ran() {
		inputs = append(inputs, argumentAfter(command, "-i"))
	}

	return inputs
}

func argumentAfter(command *process.Command, name string) string {
	return command.Args[slices.Index(command.Args, name)+1]
}

func playlistWith(client *laraveltest.Client, owner models.User, song models.Song) models.Playlist {
	playlist := client.Create(factories.PlaylistOwnedBy(owner))
	client.Create(factories.PlaylistEntry.For("playlist", playlist).For("song", song).For("user", owner))

	return playlist
}

func songOfLength(client *laraveltest.Client, owner models.User, length float64) models.Song {
	return client.Create(factories.Song, func(song *models.Song) { song.OwnerID, song.Length = &owner.ID, length })
}

func startRadio(t *testing.T, client *laraveltest.Client, owner models.User, path string) string {
	return signedPathOf(t, client.ActingAs(&owner).PostJSON(path, nil))
}

func TestOnlyTheOwnerManagesAPlaylistsRadio(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	colleague := client.Create(factories.User.State(factories.InOrganizationOf(owner)))
	path := "/api/playlists/" + client.Create(factories.PlaylistOwnedBy(owner)).ID + "/radio"

	for _, manage := range []func(string) *webtest.Response{
		func(path string) *webtest.Response { return client.ActingAs(&colleague).GetJSON(path) },
		func(path string) *webtest.Response { return client.ActingAs(&colleague).PostJSON(path, nil) },
		func(path string) *webtest.Response { return client.ActingAs(&colleague).DeleteJSON(path, nil) },
	} {
		manage(path).AssertForbidden()
	}
	client.AssertDatabaseCount("playlist_radios", 0)
}

func TestARadioKeepsItsLinkUntilItIsStopped(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	path := "/api/playlists/" + client.Create(factories.PlaylistOwnedBy(owner)).ID + "/radio"

	link := startRadio(t, client, owner, path)
	if again := startRadio(t, client, owner, path); again != link {
		t.Fatalf("%s became %s", link, again)
	}

	client.ActingAs(&owner).DeleteJSON(path, nil).AssertNoContent()
	client.ActingAs(&owner).GetJSON(path).AssertOK().AssertJSONPath("url", nil)
	client.Get(link).AssertNotFound()
	client.Get("/radio/unknown/other.mp3").AssertNotFound()
}

func TestAnyoneWithTheLinkHearsThePlaylist(t *testing.T) {
	for name, length := range map[string]float64{"a song": 100, "a song of unknown length": 0} {
		t.Run(name, func(t *testing.T) {
			client := broadcastingClient(t)
			owner := client.Create(factories.User)
			song := songOfLength(client, owner, length)
			playlist := playlistWith(client, owner, song)
			link := startRadio(t, client, owner, "/api/playlists/"+playlist.ID+"/radio")
			processes := playOnce(client)

			assertBody(t, client.WithHeader("Icy-MetaData", "1").Get(link).
				AssertOK().
				AssertHeader("Content-Type", "audio/mpeg").
				AssertHeader("Icy-Metaint", "16000").
				AssertHeader("Icy-Name", playlist.Name), "audio\n")

			if inputs := inputsOf(processes); inputs[0] != song.Path {
				t.Fatalf("played %v", inputs)
			}
		})
	}
}

func TestALateListenerLandsInTheMiddleOfTheSong(t *testing.T) {
	client := broadcastingClient(t)
	owner := client.Create(factories.User)
	playlist := playlistWith(client, owner, songOfLength(client, owner, 100))
	radio := client.Create(factories.PlaylistRadio.For("playlist", playlist), func(radio *models.PlaylistRadio) {
		radio.StartedAt = client.Now().Add(-230 * time.Second)
	})
	processes := playOnce(client)

	client.Get("/radio/" + radio.Token + "/stream.mp3").AssertOK()

	if offset := argumentAfter(processes.Ran()[0], "-ss"); offset != "30.000" && offset != "31.000" {
		t.Fatalf("started at %s", offset)
	}
}

func TestAListenerWhoTunesInDuringABrokenSongHearsTheNextLoop(t *testing.T) {
	client := broadcastingClient(t)
	owner := client.Create(factories.User)
	song := songOfLength(client, owner, 100)
	playlist := playlistWith(client, owner, song)
	radio := client.Create(factories.PlaylistRadio.For("playlist", playlist), func(radio *models.PlaylistRadio) {
		radio.StartedAt = client.Now().Add(-50 * time.Second)
	})
	processtest.New(client).
		Respond("*libmp3lame*", processtest.NewSequence(
			processtest.Result{ExitCode: 1},
			processtest.Result{Output: "audio\n"},
		).WhenEmpty(processtest.Result{ExitCode: 1})).
		PreventStrayProcesses()

	assertBody(t, client.Get("/radio/"+radio.Token+"/stream.mp3").AssertOK(), "audio\n")
}

func TestAnEpisodeOnTheRadioIsKoelsOwnCopy(t *testing.T) {
	client := broadcastingClient(t)
	subscription := client.Create(factories.PodcastSubscription)
	episode := client.Create(factories.Song, episodeOf(subscription.PodcastID), func(song *models.Song) {
		song.Path = "https://cdn.example.com/one.mp3"
	})
	playlist := playlistWith(client, *subscription.User, episode)
	link := startRadio(t, client, *subscription.User, "/api/playlists/"+playlist.ID+"/radio")
	fakeEpisodeHost(client)
	processes := playOnce(client)

	assertBody(t, client.Get(link).AssertOK(), "audio\n")

	if inputs := inputsOf(processes); inputs[0][0] != '/' {
		t.Fatalf("played %v", inputs)
	}
}

func TestEachUserHasARadioOfTheirOwnFavorites(t *testing.T) {
	client := broadcastingClient(t)
	user, other := client.Create(factories.User), client.Create(factories.User)
	liked, skipped := songOfLength(client, user, 100), songOfLength(client, user, 100)
	client.ActingAs(&user).PostJSON("/api/favorites/toggle", map[string]string{"type": string(enums.FavoritePlayable), "id": liked.ID}).AssertCreated()
	link := startRadio(t, client, user, "/api/favorites/radio")
	processes := playOnce(client)

	client.ActingAs(&other).GetJSON("/api/favorites/radio").AssertOK().AssertJSONPath("url", nil)
	client.ActingAs(&other).DeleteJSON("/api/favorites/radio", nil).AssertNoContent()
	client.Get(link).AssertOK().AssertHeader("Icy-Name", "Favorites").AssertHeaderMissing("Icy-Metaint")

	if inputs := inputsOf(processes); inputs[0] != liked.Path || slices.Contains(inputs, skipped.Path) {
		t.Fatalf("played %v", inputs)
	}

	client.ActingAs(&user).DeleteJSON("/api/favorites/radio", nil).AssertNoContent()
	client.Get(link).AssertNotFound()
}

func TestTheDemoTakesNoPodcastStationOrRadio(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"KOEL_DEMO": "true"}))
	user := client.Create(factories.User)
	acting := client.ActingAs(&user)

	for _, path := range []string{
		"/api/playlists/" + client.Create(factories.PlaylistOwnedBy(user)).ID + "/radio", "/api/favorites/radio",
		"/api/radio/stations", "/api/podcasts",
	} {
		acting.PostJSON(path, nil).AssertStatus(http.StatusForbidden)
	}

	if count, err := model.Query[models.PlaylistRadio]().Count(client.Context()); count != 0 || err != nil {
		t.Fatalf("started %d radios, %v", count, err)
	}
}
