package feature_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/services/tokens"
	"app/tests"
)

func TestLoggingInGivesAnAPITokenAndAnAudioToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	response := client.PostJSON("/api/me", map[string]string{"email": user.Email, "password": factories.Password}).
		AssertOK().
		AssertJSONStructure([]any{"token", "audio-token"})

	composite := response.JSON[tokens.Composite]()
	client.WithToken(composite.Token).GetJSON("/api/songs").AssertOK()
	client.WithToken(composite.AudioToken).GetJSON("/api/songs").AssertUnauthorized()
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/me", map[string]string{"email": user.Email, "password": "wrong"}).
		AssertUnauthorized().
		AssertJSON(map[string]string{"message": "Invalid credentials"})
}

func TestAUserPendingDeletionCannotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.DeletionRequestedAt = new(client.Now()) })

	client.PostJSON("/api/me", map[string]string{"email": user.Email, "password": factories.Password}).AssertUnauthorized()
}

func TestARefusedUserGetsNeitherTokensNorATwoFactorChallenge(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).CheckLogin = func(context.Context, models.User) error {
		return &web.Error{Status: http.StatusForbidden, Message: "Not today."}
	}

	for name, user := range map[string]models.User{
		"a user with a password alone": client.Create(factories.User),
		"a user with two-factor login": client.Create(factories.User.State(factories.WithTwoFactor(twoFactorSecret))),
	} {
		t.Run(name, func(t *testing.T) {
			client.PostJSON("/api/me", map[string]string{"email": user.Email, "password": factories.Password}).
				AssertForbidden().
				AssertJSON(map[string]string{"message": "Not today."})
		})
	}
}

func TestATokenGivenWithoutItsIDStillAuthenticates(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	token, err := tokens.Issue(client.Context(), user, tokens.EveryAbility)
	if err != nil {
		t.Fatal(err)
	}

	_, secret, _ := strings.Cut(token, "|")
	client.WithToken(secret).GetJSON("/api/songs").AssertOK()
}

func TestAnExpiredTokenIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	token, err := tokens.Issue(client.Context(), user, tokens.EveryAbility)
	if err != nil {
		t.Fatal(err)
	}

	stored, err := tokens.Find(client.Context(), token)
	if err != nil {
		t.Fatal(err)
	}

	if err := model.Update(client.Context(), stored, map[string]any{"expires_at": client.Now().Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}

	client.WithToken(token).GetJSON("/api/songs").AssertUnauthorized()
}

func TestAGuestBrowserGoesToTheHomePage(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().WithHeader("Accept", "text/html").Get("/api/songs").AssertRedirect("/")
}

func TestAGuestAppGetsAPlainUnauthenticatedError(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/songs").AssertUnauthorized().AssertExactJSON(map[string]string{"error": "Unauthenticated."})
}

func TestUserMiddlewareKnowsWhoeverLoggedIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	composite, err := tokens.CreateComposite(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}

	services.From(client.Context()).UserMiddleware.Append(web.MiddlewareFunc(func(r *web.Request, _ web.Next) *web.Response {
		return web.Text(r.User[models.User]().Email)
	}))

	for login, response := range map[string]*webtest.Response{
		"an API token":   client.WithToken(composite.Token).GetJSON("/api/songs"),
		"an audio token": client.Get("/play/any?t=" + composite.AudioToken),
		"a Subsonic key": client.Get("/rest/ping?apiKey=" + user.SubsonicAPIKey.Value),
	} {
		if response.Body != user.Email {
			t.Errorf("%s: want the middleware's answer, got %d %s", login, response.Status, response.Body)
		}
	}
}

func TestLoggingOutDeletesTheAPITokenAndItsAudioToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	composite, err := tokens.CreateComposite(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(composite.Token).DeleteJSON("/api/me").AssertNoContent()

	client.AssertDatabaseCount("personal_access_tokens", 0)
}

func TestLoggingOutOtherSessionsKeepsTheCurrentOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	current, err := tokens.CreateComposite(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}

	other, err := tokens.CreateComposite(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(current.Token).DeleteJSON("/api/me/sessions/others").AssertNoContent()

	client.WithToken(current.Token).GetJSON("/api/songs").AssertOK()
	client.WithToken(other.Token).GetJSON("/api/songs").AssertUnauthorized()
	client.AssertDatabaseCount("personal_access_tokens", 2)
}

func TestAOneTimeTokenLogsInOnce(t *testing.T) {
	client := tests.New(t)

	response := tests.LogIn(client).GetJSON("/api/one-time-token").AssertOK()
	token := response.JSON[map[string]string]()["token"]

	client.PostJSON("/api/me/otp", map[string]string{"token": token}).
		AssertOK().
		AssertJSONStructure([]any{"token", "audio-token"})

	client.PostJSON("/api/me/otp", map[string]string{"token": token}).AssertUnauthorized()
}
