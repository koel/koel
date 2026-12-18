package feature_test

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

type emailChange struct {
	client *laraveltest.Client
	mails  *mailtest.Fake
	user   models.User
}

func newEmailChange(t *testing.T, with ...laraveltest.Option) emailChange {
	client := tests.New(t, append([]laraveltest.Option{
		tests.WithMailer, laraveltest.Env(map[string]string{"APP_URL": "https://music.example.com"}),
	}, with...)...)
	fake := mailtest.New(client)
	user := client.Create(factories.User, func(user *models.User) { user.Email = "current@koel.dev" })

	return emailChange{client: client, mails: fake, user: user}
}

func (change emailChange) request(email string) string {
	change.client.ActingAs(&change.user).
		PutJSON("/api/me", map[string]string{"name": change.user.Name, "email": email}).
		AssertOK().
		AssertJSONPath("email", "current@koel.dev")

	queued := change.mails.Queued[mails.ConfirmEmailChange]()
	link := queued[len(queued)-1].Mailable.URL
	prefix, encoded, _ := strings.Cut(link, "/email-change/")
	if !strings.HasPrefix(prefix, "https://music.example.com") {
		return ""
	}
	path, _ := base64.StdEncoding.DecodeString(encoded)

	return "/api/" + string(path)
}

func (change emailChange) assertEmail(t *testing.T, want string) {
	t.Helper()

	if got := reloadedUser(t, change.client, change.user).Email; got != want {
		t.Fatalf("want %s, got %s", want, got)
	}
}

func (change emailChange) update(t *testing.T, values map[string]any) {
	t.Helper()

	stored := reloadedUser(t, change.client, change.user)
	if err := model.Update(change.client.Context(), &stored, values); err != nil {
		t.Fatal(err)
	}
}

func TestANewEmailTakesEffectOnceConfirmed(t *testing.T) {
	change := newEmailChange(t)
	path := change.request("new@koel.dev")

	change.mails.AssertQueued(func(_ mails.ConfirmEmailChange, sent mail.QueuedEmail) bool {
		return sent.HasTo("new@koel.dev")
	})
	change.mails.AssertQueued(func(_ mails.EmailChangeRequested, sent mail.QueuedEmail) bool {
		return sent.HasTo("current@koel.dev")
	})

	guest := change.client.NewBrowser()
	guest.PostJSON(path, map[string]string{"email": "evil@koel.dev"}).AssertNoContent()
	change.assertEmail(t, "new@koel.dev")

	guest.PostJSON(path, nil).AssertForbidden()
}

func TestEveryLinkInAMailStartsWithTheReceiversAddress(t *testing.T) {
	change := newEmailChange(t)
	services.From(change.client.Context()).HomeURL = func(_ context.Context, user models.User) string {
		return "https://" + strings.ReplaceAll(user.Email, "@", ".")
	}

	change.request("new@koel.dev")
	change.client.PostJSON("/api/forgot-password", map[string]string{"email": change.user.Email}).AssertNoContent()
	boss := admin(change.client)
	change.client.ActingAs(&boss).
		PostJSON("/api/invitations", map[string]any{"emails": []string{"invited@koel.dev"}, "role": "user"}).
		AssertOK()

	confirmation := change.mails.Queued[mails.ConfirmEmailChange]()[0]
	reset := change.mails.Queued[mails.ResetPassword]()[0]
	invitation := change.mails.Queued[mails.UserInvite]()[0]
	for link, address := range map[string]string{
		confirmation.Mailable.URL: "https://current.koel.dev/",
		reset.Mailable.URL:        "https://current.koel.dev/",
		invitation.Mailable.URL:   "https://invited.koel.dev/",
	} {
		if !strings.HasPrefix(link, address) {
			t.Errorf("want a link at %s, got %s", address, link)
		}
	}

	if body := reset.HTML + reset.Text; strings.Contains(body, "music.example.com") || !strings.Contains(body, `href="https://current.koel.dev"`) {
		t.Errorf("the mail links to another address: %s", body)
	}
}

func TestAnEmailChangeLinkIsRefused(t *testing.T) {
	for _, test := range []struct {
		name    string
		change  func(t *testing.T, change emailChange, path string) string
		status  int
		message string
	}{
		{"with another address", func(_ *testing.T, _ emailChange, path string) string {
			return strings.Replace(path, url.QueryEscape("new@koel.dev"), url.QueryEscape("evil@koel.dev"), 1)
		}, http.StatusForbidden, "Invalid signature."},
		{"a day later", func(_ *testing.T, change emailChange, path string) string {
			change.client.Travel(24*time.Hour + time.Minute)

			return path
		}, http.StatusForbidden, "This link has expired."},
		{"after a newer request", func(_ *testing.T, change emailChange, path string) string {
			change.request("newer@koel.dev")

			return path
		}, http.StatusForbidden, "Forbidden"},
		{"after the email changed otherwise", func(t *testing.T, change emailChange, path string) string {
			change.update(t, map[string]any{"email": "current2@koel.dev"})

			return path
		}, http.StatusForbidden, "Forbidden"},
		{"once the account uses SSO", func(t *testing.T, change emailChange, path string) string {
			change.update(t, map[string]any{"sso_provider": "Google", "sso_id": "123"})

			return path
		}, http.StatusForbidden, "Forbidden"},
		{"when someone took the address", func(_ *testing.T, change emailChange, path string) string {
			change.client.Create(factories.User, func(user *models.User) { user.Email = "new@koel.dev" })

			return path
		}, http.StatusConflict, "Conflict"},
	} {
		t.Run(test.name, func(t *testing.T) {
			change := newEmailChange(t)
			path := test.change(t, change, change.request("new@koel.dev"))
			before := reloadedUser(t, change.client, change.user).Email

			change.client.NewBrowser().PostJSON(path, nil).
				AssertStatus(test.status).
				AssertJSONPath("message", test.message)

			change.assertEmail(t, before)
		})
	}
}

func TestAChangedPasswordCancelsAPendingEmailChange(t *testing.T) {
	for name, changePassword := range map[string]func(t *testing.T, change emailChange){
		"by the user": func(_ *testing.T, change emailChange) {
			change.client.ActingAs(&change.user).PutJSON("/api/me/password", map[string]string{
				"current_password": factories.Password, "new_password": newPassword,
			}).AssertSuccessful()
		},
		"by an admin": func(_ *testing.T, change emailChange) {
			boss := colleagueOf(change.client, change.user, enums.RoleAdmin)
			payload := userPayload(change.user, enums.RoleUser)
			payload["password"] = newPassword
			change.client.ActingAs(&boss).PutJSON("/api/users/"+*change.user.PublicID, payload).AssertOK()
		},
		"with a reset link": func(_ *testing.T, change emailChange) {
			guest := change.client.NewBrowser()
			guest.PostJSON("/api/forgot-password", map[string]string{"email": change.user.Email}).AssertNoContent()
			link := change.mails.Queued[mails.ResetPassword]()[0].Mailable.URL
			decoded, _ := base64.StdEncoding.DecodeString(link[strings.LastIndex(link, "/")+1:])
			_, token, _ := strings.Cut(string(decoded), "|")
			guest.PostJSON("/api/reset-password", map[string]string{
				"email": change.user.Email, "token": token, "password": newPassword,
			}).AssertNoContent()
		},
	} {
		t.Run(name, func(t *testing.T) {
			change := newEmailChange(t)
			path := change.request("evil@koel.dev")

			changePassword(t, change)

			change.client.NewBrowser().PostJSON(path, nil).AssertForbidden()
			change.assertEmail(t, "current@koel.dev")
		})
	}
}

func TestAnSSOUserChangesTheirNameButNotTheirEmail(t *testing.T) {
	client := tests.New(t, tests.WithMailer)
	fake := mailtest.New(client)
	user := client.Create(factories.User, func(user *models.User) {
		user.SSOProvider = new("Google")
		user.SSOID = new("123")
	})

	client.ActingAs(&user).PutJSON("/api/me", map[string]string{"name": "Renamed", "email": "new@koel.dev"}).
		AssertOK().
		AssertJSONPath("name", "Renamed").
		AssertJSONPath("email", user.Email)

	fake.AssertNothingSent()
}
