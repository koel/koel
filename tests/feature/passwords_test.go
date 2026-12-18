package feature_test

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services/sso"
	"app/services/tokens"
	"app/tests"
)

const newPassword = "new-secret-1234"

func hasPassword(t *testing.T, client *laraveltest.Client, user models.User, password string) bool {
	stored, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}

	return hash.Check(password, stored.AuthPassword())
}

func TestAUserResetsTheirPasswordWithTheEmailedLink(t *testing.T) {
	client := tests.New(t, tests.WithMailer, laraveltest.Env(map[string]string{"APP_URL": "https://music.example.com"}))
	fake := mailtest.New(client)
	user := client.Create(factories.User)

	if _, err := tokens.Issue(client.Context(), user, tokens.EveryAbility); err != nil {
		t.Fatal(err)
	}

	client.WithHeader("X-Forwarded-Host", "evil.example").
		PostJSON("/api/forgot-password", map[string]string{"email": user.Email}).
		AssertNoContent()

	queued := fake.Queued[mails.ResetPassword]()
	if len(queued) != 1 {
		t.Fatalf("want one reset email, got %d", len(queued))
	}

	url := queued[0].Mailable.URL
	if !strings.HasPrefix(url, "https://music.example.com/") || !strings.Contains(url, "/reset-password/") {
		t.Fatalf("unexpected reset link %s", url)
	}

	decoded, _ := base64.StdEncoding.DecodeString(url[strings.LastIndex(url, "/")+1:])
	email, token, _ := strings.Cut(string(decoded), "|")
	if email != user.Email {
		t.Fatalf("the link is for %s", email)
	}

	client.PostJSON("/api/reset-password", map[string]string{"email": user.Email, "token": "wrong", "password": newPassword}).
		AssertUnprocessable().
		AssertInvalid("token")

	client.PostJSON("/api/reset-password", map[string]string{"email": user.Email, "token": token, "password": newPassword}).
		AssertNoContent()

	client.AssertDatabaseCount("personal_access_tokens", 0)
	fake.AssertQueued(func(mails.PasswordChanged, mail.QueuedEmail) bool { return true })

	client.PostJSON("/api/me", map[string]string{"email": user.Email, "password": newPassword}).AssertOK()
}

func TestResettingThePasswordAcceptsAPendingInvitation(t *testing.T) {
	client := tests.New(t)
	fake := mailtest.New(client)
	user := client.Create(factories.User, func(user *models.User) {
		user.InvitationToken = new("invitation")
		user.InvitedAt = new(client.Now())
	})

	client.PostJSON("/api/forgot-password", map[string]string{"email": user.Email}).AssertNoContent()

	url := fake.Queued[mails.ResetPassword]()[0].Mailable.URL
	decoded, _ := base64.StdEncoding.DecodeString(url[strings.LastIndex(url, "/")+1:])
	_, token, _ := strings.Cut(string(decoded), "|")

	client.PostJSON("/api/reset-password", map[string]string{"email": user.Email, "token": token, "password": newPassword}).
		AssertNoContent()

	accepted, _ := model.Find[models.User](client.Context(), user.ID)
	if accepted.IsProspect() || accepted.InvitationToken != nil {
		t.Fatal("the invitation should be accepted")
	}
}

func TestAnUnknownEmailGetsTheSameAnswer(t *testing.T) {
	client := tests.New(t)
	fake := mailtest.New(client)

	client.PostJSON("/api/forgot-password", map[string]string{"email": "nobody@koel.dev"}).AssertNoContent()

	fake.AssertNothingSent()
}

func TestResettingAPasswordIsOffInDemo(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"KOEL_DEMO": "true"}))
	user := client.Create(factories.User)

	client.PostJSON("/api/reset-password", map[string]string{"email": user.Email, "password": newPassword, "token": "token"}).
		AssertForbidden()
}

func TestChangingThePasswordEndsOtherSessionsAndGivesAFreshToken(t *testing.T) {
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

	response := client.WithToken(current.Token).
		PutJSON("/api/me/password", map[string]string{"current_password": factories.Password, "new_password": newPassword}).
		AssertNoContent()

	fresh := response.Header.Get("Authorization")
	client.WithToken(fresh).GetJSON("/api/songs").AssertOK()
	client.WithToken(current.Token).GetJSON("/api/songs").AssertUnauthorized()
	client.WithToken(other.Token).GetJSON("/api/songs").AssertUnauthorized()
	client.WithToken(current.AudioToken).GetJSON("/api/songs").AssertUnauthorized()
	client.AssertDatabaseCount("personal_access_tokens", 2)

	if !hasPassword(t, client, user, newPassword) {
		t.Fatal("the password should have changed")
	}
}

func TestChangingAPasswordNeedsBothPasswords(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PutJSON("/api/me/password", map[string]string{"current_password": factories.Password}).
		AssertUnprocessable()
	client.ActingAs(&user).PutJSON("/api/me/password", map[string]string{"new_password": newPassword}).
		AssertUnprocessable().
		AssertInvalidMessage("current_password", "Invalid current password")

	if !hasPassword(t, client, user, factories.Password) {
		t.Fatal("the password should be unchanged")
	}
}

func TestAUserWithoutAPasswordSetsOneWithoutTheCurrentOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.Password = new("") })

	client.ActingAs(&user).PutJSON("/api/me/password", map[string]string{"new_password": newPassword}).AssertNoContent()

	if !hasPassword(t, client, user, newPassword) {
		t.Fatal("the password should be set")
	}
}

func TestAReverseProxyUserCannotChangeThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) {
		user.Password = nil
		user.SSOProvider = new(sso.ReverseProxy)
		user.SSOID = new("abc123")
	})

	client.ActingAs(&user).PutJSON("/api/me/password", map[string]string{"new_password": newPassword}).AssertForbidden()
}

func TestChangingAPasswordDoesNothingInDemo(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"KOEL_DEMO": "true"}))
	user := client.Create(factories.User)

	client.ActingAs(&user).
		PutJSON("/api/me/password", map[string]string{"current_password": factories.Password, "new_password": newPassword}).
		AssertNoContent()

	if !hasPassword(t, client, user, factories.Password) {
		t.Fatal("the password should be unchanged")
	}
}

func TestProductionPasswordsMustBeStrongAndUnleaked(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production"}))
	pwned := httpclienttest.New(client).Respond("api.pwnedpasswords.com/range/*", httpclienttest.Text(leakedSuffixes("Leaked-Pass-1!")))
	user := client.Create(factories.User)

	client.ActingAs(&user).PutJSON("/api/me/password", map[string]string{"current_password": factories.Password, "new_password": "Short12!"}).
		AssertInvalid("new_password")

	client.ActingAs(&user).PutJSON("/api/me/password", map[string]string{"current_password": factories.Password, "new_password": "Leaked-Pass-1!"}).
		AssertInvalid("new_password")

	client.ActingAs(&user).PutJSON("/api/me/password", map[string]string{"current_password": factories.Password, "new_password": "Unleaked-Pass-1!"}).
		AssertNoContent()

	pwned.AssertSentCount(2)
}

func leakedSuffixes(password string) string {
	sum := sha1.Sum([]byte(password))
	hash := strings.ToUpper(hex.EncodeToString(sum[:]))

	return "0000000000000000000000000000000000A:0\r\n" + hash[5:] + ":42\r\n"
}
