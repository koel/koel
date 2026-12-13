package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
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
