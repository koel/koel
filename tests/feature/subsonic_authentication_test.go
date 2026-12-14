package feature_test

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json/v2"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type subsonicClient struct {
	*laraveltest.Client
	user models.User
}

func subsonicClientOf(client *laraveltest.Client, user models.User) subsonicClient {
	return subsonicClient{client, user}
}

func (client subsonicClient) call(endpoint string, parameters ...string) *webtest.Response {
	query := url.Values{"apiKey": {client.user.SubsonicAPIKey.Value}, "f": {"json"}}
	for i := 0; i < len(parameters); i += 2 {
		query.Add(parameters[i], parameters[i+1])
	}

	return client.Get("/rest/" + endpoint + "?" + query.Encode())
}

func answerOf[T any](t *testing.T, response *webtest.Response) T {
	t.Helper()

	var answer struct {
		Body T `json:"subsonic-response"`
	}
	response.AssertOK()
	if err := json.Unmarshal([]byte(response.Body), &answer, json.MatchCaseInsensitiveNames(true)); err != nil {
		t.Fatal(err)
	}
	assertSubsonicStatus(t, response, "ok")

	return answer.Body
}

func assertSubsonicStatus(t *testing.T, response *webtest.Response, want string) {
	t.Helper()

	response.AssertOK().AssertJSONPath("subsonic-response.status", want)
}

func assertSubsonicError(t *testing.T, response *webtest.Response, code int) {
	t.Helper()

	assertSubsonicStatus(t, response, "failed")
	response.AssertJSONPath("subsonic-response.error.code", code)
}

func TestSubsonicClientsSignInWithTheAPIKeyInAnyForm(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	leaving := client.Create(factories.User, func(user *models.User) { user.DeletionRequestedAt = new(client.Now()) })
	key := user.SubsonicAPIKey.Value
	token := func(key string) string {
		sum := md5.Sum([]byte(key + "salt"))

		return hex.EncodeToString(sum[:])
	}

	for name, test := range map[string]struct {
		credentials url.Values
		code        int
	}{
		"an API key":                 {url.Values{"apiKey": {key}}, 0},
		"a wrong API key":            {url.Values{"apiKey": {"wrong"}}, 40},
		"a key before a password":    {url.Values{"apiKey": {"wrong"}, "u": {user.Email}, "p": {key}}, 40},
		"a token":                    {url.Values{"u": {user.Email}, "t": {token(key)}, "s": {"salt"}}, 0},
		"an uppercase token":         {url.Values{"u": {user.Email}, "t": {strings.ToUpper(token(key))}, "s": {"salt"}}, 0},
		"a token without its salt":   {url.Values{"u": {user.Email}, "t": {token(key)}}, 10},
		"a token of another key":     {url.Values{"u": {user.Email}, "t": {token("other")}, "s": {"salt"}}, 40},
		"a password":                 {url.Values{"u": {user.Email}, "p": {key}}, 0},
		"an encoded password":        {url.Values{"u": {user.Email}, "p": {"enc:" + hex.EncodeToString([]byte(key))}}, 0},
		"a badly encoded password":   {url.Values{"u": {user.Email}, "p": {"enc:xyz"}}, 40},
		"the password of the web":    {url.Values{"u": {user.Email}, "p": {factories.Password}}, 40},
		"an unknown username":        {url.Values{"u": {"nobody@example.com"}, "p": {key}}, 40},
		"a username alone":           {url.Values{"u": {user.Email}}, 10},
		"nothing":                    {url.Values{}, 10},
		"a user who asked to leave":  {url.Values{"apiKey": {leaving.SubsonicAPIKey.Value}}, 40},
		"an API key given twice":     {url.Values{"apiKey": {key, key}}, 10},
		"an API key without a value": {url.Values{"apiKey": {" "}, "u": {user.Email}, "p": {key}}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			test.credentials.Set("f", "json")
			for _, response := range []*webtest.Response{
				client.Get("/rest/ping.view?" + test.credentials.Encode()),
				client.Post("/rest/ping", test.credentials),
			} {
				if test.code == 0 {
					assertSubsonicStatus(t, response, "ok")
				} else {
					assertSubsonicError(t, response, test.code)
				}
			}
		})
	}
}

func TestTooManyWrongSubsonicCredentialsAreRefusedWhileRightOnesStillWork(t *testing.T) {
	client := tests.New(t).Freeze()
	user := client.Create(factories.User)
	key := user.SubsonicAPIKey.Value

	for name, test := range map[string]struct {
		wrong, right url.Values
		limit        int
	}{
		"password": {url.Values{"u": {user.Email}, "p": {"wrong"}}, url.Values{"u": {user.Email}, "p": {key}}, 10},
		"API key":  {url.Values{"apiKey": {"wrong"}}, url.Values{"apiKey": {key}}, 60},
	} {
		t.Run(name, func(t *testing.T) {
			wrong, right := "/rest/ping?f=json&"+test.wrong.Encode(), "/rest/ping?f=json&"+test.right.Encode()
			for range test.limit {
				assertSubsonicError(t, client.Get(wrong), 40)
			}

			client.Get(wrong).
				AssertTooManyRequests().
				AssertHeaderPresent("Retry-After").
				AssertJSONPath("subsonic-response.error.code", 0)
			assertSubsonicStatus(t, client.Get(right), "ok")
			assertSubsonicError(t, client.WithIP("198.51.100.7").Get(wrong), 40)
		})
	}
}

func TestSubsonicParametersAreReadLeniently(t *testing.T) {
	client := newSubsonicClient(t)
	key := client.user.SubsonicAPIKey.Value

	for _, body := range []string{"name=A;B", "name=50%&f=json", "name=1%25+%zz&musicFolderId=1&musicFolderId=2"} {
		form := "f=json&apiKey=" + key + "&" + body
		assertSubsonicStatus(t, client.PostBody("/rest/createPlaylist", "application/x-www-form-urlencoded", []byte(form)), "ok")
		assertSubsonicStatus(t, client.Get("/rest/createPlaylist?"+form), "ok")
	}

	for _, name := range []string{"A;B", "50%", "1% %zz"} {
		client.AssertDatabaseHas("playlists", db.Values{"name": name})
	}
	client.AssertDatabaseCount("playlists", 6)
}

func TestSubsonicAnswersInTheFormatAsked(t *testing.T) {
	const envelope = `"version":"1.16.1","type":"koel","serverVersion":`

	client := tests.New(t)
	key := client.Create(factories.User).SubsonicAPIKey.Value

	client.Get("/rest/getLicense?apiKey="+key).
		AssertOK().
		AssertHeader("Content-Type", "application/xml").
		AssertSeeInOrder(`<subsonic-response status="ok" version="1.16.1" type="koel"`, `openSubsonic="true"><license `, `valid="true"`)
	client.Get("/rest/ping?f=json&apiKey="+key).
		AssertHeader("Content-Type", "application/json").
		AssertSee(`{"subsonic-response":{"status":"ok",` + envelope)
	client.Post("/rest/ping", url.Values{"f": {"jsonp"}, "callback": {"app.receive"}, "apiKey": {key}}).
		AssertHeader("Content-Type", "text/javascript").
		AssertSee(`/**/app.receive({"subsonic-response":{"status":"ok",` + envelope)
	assertSubsonicError(t, client.Get("/rest/ping?f=jsonp&callback=alert(1)&apiKey="+key), 10)
}

func TestSubsonicErrorsKeepTheFormatAsked(t *testing.T) {
	client := tests.New(t)
	key := client.Create(factories.User).SubsonicAPIKey.Value

	assertSubsonicError(t, client.Post("/rest/getSong", url.Values{"f": {"json"}, "apiKey": {key}, "id": {"unknown"}}), 70)
	assertSubsonicError(t, client.Get("/rest/getSong?f=json&id=1&id=2&apiKey="+key), 10)
	assertSubsonicError(t, client.Get("/rest/getVideos?f=json&apiKey="+key), 70)
	client.Delete("/rest/ping?f=json&apiKey="+key).AssertMethodNotAllowed().AssertJSONPath("subsonic-response.error.code", 0)
	client.Get("/rest/getSong?apiKey=" + key).AssertOK().AssertSee(`<error code="10" message="Required parameter is missing."`)
}

func TestDisabledFeaturesAreNotFoundInSubsonic(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PODCASTS_ENABLED": "false", "RADIO_ENABLED": "false"}))
	subsonic := subsonicClientOf(client, client.Create(factories.User))

	assertSubsonicError(t, subsonic.call("getPodcasts"), 70)
	assertSubsonicError(t, subsonic.call("getInternetRadioStations"), 70)
}

func TestTheOpenSubsonicExtensionsArePublic(t *testing.T) {
	client := tests.New(t)

	response := client.Get("/rest/getOpenSubsonicExtensions.view?f=json")

	assertSubsonicStatus(t, response, "ok")
	response.AssertJSONPath("subsonic-response.openSubsonicExtensions.0.name", "apiKeyAuthentication")
}
