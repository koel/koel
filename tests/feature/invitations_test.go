package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/enums"
	"app/mails"
	"app/models"
	"app/services/invitations"
	"app/tests"
)

func TestInvitedPeopleAcceptAndLogIn(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_URL": "https://music.example.com"}))
	fake := mailtest.New(client)
	boss := admin(client)

	client.ActingAs(&boss).PostJSON("/api/invitations", map[string]any{
		"emails": []string{"one@koel.dev", "two@koel.dev", "One@koel.dev"}, "role": "admin",
	}).AssertOK().AssertJSONCount("", 2).AssertJSONPath("0.is_prospect", true).AssertJSONPath("0.role", "admin")

	fake.AssertQueued(func(_ mails.UserInvite, sent mail.QueuedEmail) bool { return sent.HasTo("two@koel.dev") })
	invitation := fake.Queued[mails.UserInvite]()[0].Mailable
	prefix, token, _ := strings.Cut(invitation.URL, "/invitation/accept/")
	if !strings.HasPrefix(prefix, "https://music.example.com") || invitation.InviterName != boss.Name {
		t.Fatal("the mail should link to this Koel and name the inviter")
	}

	guest := client.NewBrowser()
	guest.GetJSON("/api/invitations?token="+token).AssertOK().AssertJSONPath("email", "one@koel.dev")

	acceptance := map[string]string{"token": token, "name": "One", "password": newPassword}
	composite := guest.PostJSON("/api/invitations/accept", acceptance).AssertOK().JSON[map[string]string]()
	guest.WithToken(composite["token"]).GetJSON("/api/me").
		AssertOK().
		AssertJSONPath("name", "One").
		AssertJSONPath("role", "admin").
		AssertJSONPath("is_prospect", false).
		AssertJSONPath("organization_id", boss.OrganizationID)

	guest.PostJSON("/api/invitations/accept", acceptance).
		AssertNotFound().
		AssertJSONPath("message", "The invitation token is invalid.")
}

func TestInvitationsNeedTheRightToManageUsersAndTheirRole(t *testing.T) {
	client := tests.Plus(tests.New(t))
	listener := client.Create(factories.UserWithRole(enums.RoleUser))
	manager := client.Create(factories.UserWithRole(enums.RoleManager))
	invite := map[string]any{"emails": []string{"new@koel.dev"}, "role": "admin"}

	client.ActingAs(&listener).PostJSON("/api/invitations", invite).AssertForbidden()
	client.ActingAs(&manager).PostJSON("/api/invitations", invite).AssertUnprocessable().AssertInvalid("role")
	client.AssertDatabaseMissing("users", db.Values{"email": "new@koel.dev"})
}

func TestNobodyIsInvitedWhenOneAddressIsRegistered(t *testing.T) {
	client := tests.New(t)
	fake := mailtest.New(client)
	boss := admin(client)

	client.ActingAs(&boss).PostJSON("/api/invitations", map[string]any{
		"emails": []string{"new@koel.dev", boss.Email}, "role": "user",
	}).AssertUnprocessable()

	client.AssertDatabaseMissing("users", db.Values{"email": "new@koel.dev"})
	fake.AssertNothingSent()
}

func TestAnInvitationExpiresAfterAWeek(t *testing.T) {
	client := tests.New(t)
	prospect := client.Create(factories.User, invitedAt(client.Now().Add(-7*24*time.Hour-time.Minute)))
	token := *prospect.InvitationToken

	client.GetJSON("/api/invitations?token=" + token).AssertNotFound()
	client.PostJSON("/api/invitations/accept", map[string]string{"token": token, "name": "Late", "password": newPassword}).
		AssertNotFound()
}

func TestAnAdminRevokesAnInvitation(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	prospect := colleagueOf(client, boss, enums.RoleUser, invitedAt(client.Now()))

	client.ActingAs(&boss).DeleteJSON("/api/invitations", map[string]string{"email": prospect.Email}).AssertNoContent()

	client.AssertModelMissing(&prospect)
}

func TestInvitationsOutOfReachCannotBeRevoked(t *testing.T) {
	client := tests.Plus(tests.New(t))
	manager := client.Create(factories.UserWithRole(enums.RoleManager))
	listener := colleagueOf(client, manager, enums.RoleUser)
	invitedAdmin := colleagueOf(client, manager, enums.RoleAdmin, invitedAt(client.Now()))
	outsider := client.Create(factories.User, invitedAt(client.Now()))

	for _, test := range []struct {
		name          string
		user, invited models.User
		status        int
	}{
		{"by a regular user", listener, invitedAdmin, http.StatusForbidden},
		{"of nobody", manager, models.User{Email: "nobody@koel.dev"}, http.StatusNotFound},
		{"of an accepted user", manager, listener, http.StatusNotFound},
		{"of someone elsewhere", manager, outsider, http.StatusUnprocessableEntity},
	} {
		t.Run(test.name, func(t *testing.T) {
			client.ActingAs(&test.user).
				DeleteJSON("/api/invitations", map[string]string{"email": test.invited.Email}).
				AssertStatus(test.status)
		})
	}

	client.AssertModelExists(&invitedAdmin).AssertModelExists(&listener).AssertModelExists(&outsider)
}

func TestTheInvitationCarriesTheOrganizationsBrand(t *testing.T) {
	client := tests.Plus(tests.New(t))
	fake := mailtest.New(client)
	boss := admin(client)
	client.Create(factories.Setting, setting("branding", `{"name":"Little Bird","logo":null,"cover":null}`),
		func(setting *models.Setting) { setting.OrganizationID = &boss.OrganizationID })

	if _, err := invitations.Invite(client.Context(), []string{"new@koel.dev"}, enums.RoleUser, boss); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("organizations", db.Values{"id": boss.OrganizationID, "owner_id": nil})
	if name := fake.Queued[mails.UserInvite]()[0].Mailable.Brand; name != "Little Bird" {
		t.Fatalf("the mail is from %s", name)
	}
}
