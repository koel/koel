package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/tests"
)

const liveURL = "https://radio.example.com/live"

func radioClient(t *testing.T, answer httpclienttest.Answer) *laraveltest.Client {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	httpclienttest.New(client).Respond("https://radio.example.com/*", answer).PreventStrayRequests()

	return client
}

func audioOf(contents string) httpclienttest.Response {
	return httpclienttest.Text(contents).WithHeader("Content-Type", "audio/mpeg")
}

func TestAUserAddsAStationThatPlaysAudioOnce(t *testing.T) {
	client := radioClient(t, audioOf(""))
	user, other := client.Create(factories.User), client.Create(factories.User)
	details := map[string]any{"url": liveURL, "name": "Jazz FM", "is_public": true, "homepage_url": "https://example.com"}

	client.ActingAs(&user).PostJSON("/api/radio/stations", details).
		AssertCreated().
		AssertJSONPath("name", "Jazz FM").
		AssertJSONPath("is_public", true).
		AssertJSONPath("description", "").
		AssertJSONPath("permissions.edit", true)
	client.ActingAs(&user).PostJSON("/api/radio/stations", details).AssertUnprocessable()
	client.ActingAs(&other).PostJSON("/api/radio/stations", details).AssertCreated()

	guest := client.Create(factories.UserWithRole(enums.RoleGuest))
	client.ActingAs(&guest).PostJSON("/api/radio/stations", details).AssertForbidden()
}

func TestAStationMustAnswerWithAudio(t *testing.T) {
	const noAudio = "The url doesn't look like a valid radio station URL."

	for name, test := range map[string]struct {
		head, get httpclienttest.Answer
		message   string
	}{
		"a web page":          {httpclienttest.Text("Hi"), audioOf(""), noAudio},
		"HEAD refused":        {httpclienttest.Status(http.StatusMethodNotAllowed), audioOf("audio"), ""},
		"HEAD fails":          {httpclienttest.FailedConnection(), audioOf("audio"), ""},
		"a web page for GET":  {httpclienttest.FailedConnection(), httpclienttest.Text("Hi"), noAudio},
		"nothing":             {httpclienttest.FailedConnection(), httpclienttest.FailedConnection(), "The url couldn't be reached."},
		"an internal address": {httpclienttest.Status(http.StatusFound).WithHeader("Location", "http://10.0.0.1/"), audioOf(""), "The url must point to a public URL."},
	} {
		t.Run(name, func(t *testing.T) {
			client := radioClient(t, httpclienttest.AnswerFunc(func(request *httpclienttest.Request) httpclienttest.Answer {
				if request.Method == http.MethodHead {
					return test.head
				}

				return test.get
			}))

			response := tests.LogIn(client).PostJSON("/api/radio/stations", map[string]string{"url": liveURL, "name": "Radio"})

			if test.message == "" {
				response.AssertCreated()
			} else {
				response.AssertUnprocessable().AssertJSONPath("errors.url.0", test.message)
			}
		})
	}
}

func TestTheOwnerOrAManagerEditsAStation(t *testing.T) {
	client := radioClient(t, audioOf(""))
	owner := client.Create(factories.UserWithRole(enums.RoleUser))
	colleague := client.Create(factories.UserWithRole(enums.RoleUser).State(factories.InOrganizationOf(owner)))
	boss := client.Create(factories.UserWithRole(enums.RoleAdmin).State(factories.InOrganizationOf(owner)))
	station := client.Create(factories.RadioStation.For(owner, "user"), func(station *models.RadioStation) { station.URL = liveURL })
	path := "/api/radio/stations/" + station.ID
	changes := func(extra map[string]any) map[string]any {
		details := map[string]any{"url": liveURL, "name": "Renamed"}
		for key, value := range extra {
			details[key] = value
		}

		return details
	}

	client.ActingAs(&colleague).PutJSON(path, changes(nil)).AssertForbidden()
	client.ActingAs(&colleague).DeleteJSON(path, nil).AssertForbidden()
	client.ActingAs(&boss).PutJSON(path, changes(nil)).AssertOK().AssertJSONPath("name", "Renamed")

	logoAfter := func(extra map[string]any) any {
		return client.ActingAs(&owner).PatchJSON(path, changes(extra)).AssertOK().JSON[map[string]any]()["logo"]
	}
	first := logoAfter(map[string]any{"logo": pngDataURI()})
	if first == nil || logoAfter(nil) != first {
		t.Fatal("the logo isn't kept")
	}
	if second := logoAfter(map[string]any{"logo": pngDataURI()}); second == first || storedImages(client) != 1 {
		t.Fatalf("%v replaced %v, leaving %d images", second, first, storedImages(client))
	}
	if removed := logoAfter(map[string]any{"logo": nil}); removed != nil || storedImages(client) != 0 {
		t.Fatalf("%v is left, with %d images", removed, storedImages(client))
	}

	client.ActingAs(&owner).DeleteJSON(path, nil).AssertNoContent()
	client.AssertDatabaseCount("radio_stations", 0)
}

func TestAUserSeesTheirStationsAndThePublicOnesOfTheirOrganization(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	colleague := client.Create(factories.User.State(factories.InOrganizationOf(user)))
	mine := client.Create(factories.RadioStation.For(user, "user"))
	shared := client.Create(factories.RadioStation.For(colleague, "user"), publicStation)
	private := client.Create(factories.RadioStation.For(colleague, "user"))
	client.Create(factories.RadioStation, publicStation)

	found := client.ActingAs(&user).GetJSON("/api/radio/stations").AssertOK().JSON[[]identified]()
	if ids := idsOf(found); len(ids) != 2 {
		t.Fatalf("got the stations %v instead of %s and %s", ids, mine.ID, shared.ID)
	}

	for _, page := range []string{"/stream-url", "/now-playing"} {
		client.ActingAs(&user).GetJSON("/api/radio/stations/" + shared.ID + page).AssertOK()
		client.ActingAs(&user).GetJSON("/api/radio/stations/" + private.ID + page).AssertForbidden()
	}
}

func TestAStationIsRelayedWithoutItsTitlesWhichBecomeWhatIsPlaying(t *testing.T) {
	titled := "abcd\x02StreamTitle='Live Song';" + "\x00\x00\x00\x00\x00\x00\x00\x00" + "efgh"
	client := radioClient(t, audioOf(titled).WithHeader("Icy-Metaint", "4"))
	user := client.Create(factories.User)
	station := client.Create(factories.RadioStation.For(user, "user"), func(station *models.RadioStation) { station.URL = liveURL })
	path := "/api/radio/stations/" + station.ID
	acting := client.ActingAs(&user)
	acting.GetJSON(path+"/now-playing").AssertOK().AssertJSONPath("stream_title", nil)

	assertBody(t, client.Get(signedPathOf(t, acting.GetJSON(path+"/stream-url"))).
		AssertOK().
		AssertHeader("Content-Type", "audio/mpeg"), "abcdefgh")

	acting.GetJSON(path+"/now-playing").AssertOK().AssertJSONPath("stream_title", "Live Song")
}

func TestAStationIsAskedAgainWithoutTitlesAndGivesNothingWhenItFails(t *testing.T) {
	for name, test := range map[string]struct {
		second httpclienttest.Answer
		want   string
	}{
		"plays without titles": {audioOf("audio"), "audio"},
		"fails again":          {httpclienttest.FailedConnection(), ""},
		"moves inside":         {httpclienttest.Status(http.StatusFound).WithHeader("Location", "http://10.0.0.1/"), ""},
	} {
		t.Run(name, func(t *testing.T) {
			client := radioClient(t, httpclienttest.AnswerFunc(func(request *httpclienttest.Request) httpclienttest.Answer {
				if request.HasHeader("Icy-Metadata", "1") {
					return httpclienttest.Status(http.StatusBadRequest)
				}

				return test.second
			}))
			station := client.Create(factories.RadioStation, func(station *models.RadioStation) { station.URL = liveURL })
			link := signedPathOf(t, client.ActingAs(station.User).GetJSON("/api/radio/stations/"+station.ID+"/stream-url"))

			assertBody(t, client.Get(link).AssertOK(), test.want)
		})
	}
}

func TestRadioAndPodcastsAreMissingWhenTurnedOff(t *testing.T) {
	client := tests.LogIn(tests.New(t, laraveltest.Env(map[string]string{"RADIO_ENABLED": "false", "PODCASTS_ENABLED": "false"})))

	client.GetJSON("/api/radio/stations").AssertNotFound()
	client.GetJSON("/api/podcasts").AssertNotFound()
}
