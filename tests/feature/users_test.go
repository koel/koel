package feature_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/factories"
	"app/enums"
	"app/mails"
	"app/models"
	"app/services"
	"app/services/tokens"
	"app/services/users"
	"app/tests"
)

type shownUser struct {
	ID          string `json:"id"`
	Role        string `json:"role"`
	Permissions struct {
		Edit   bool `json:"edit"`
		Delete bool `json:"delete"`
	} `json:"permissions"`
	SubsonicAPIKey *string `json:"subsonic_api_key"`
}

func colleagueOf(client *laraveltest.Client, member models.User, role enums.Role, states ...func(*models.User)) models.User {
	return client.Create(factories.UserWithRole(role).State(factories.InOrganizationOf(member)), states...)
}

func reloadedUser(t *testing.T, client *laraveltest.Client, user models.User) models.User {
	t.Helper()

	stored, err := model.Query[models.User]().With("roles").Find(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}

	return stored
}

func assertRole(t *testing.T, client *laraveltest.Client, user models.User, want enums.Role) {
	t.Helper()

	if got := models.SoleRole(reloadedUser(t, client, user).Roles); got != want {
		t.Fatalf("want role %s, got %s", want, got)
	}
}

func userPayload(user models.User, role enums.Role) map[string]any {
	return map[string]any{"name": user.Name, "email": user.Email, "role": role}
}

func newUserPayload(role string) map[string]string {
	return map[string]string{"name": "Nova", "email": "nova@koel.dev", "password": newPassword, "role": role}
}

func TestTheUserListingTellsWhomTheViewerManages(t *testing.T) {
	client := tests.Plus(tests.New(t))
	manager := client.Create(factories.UserWithRole(enums.RoleManager))
	colleagueOf(client, manager, enums.RoleAdmin)
	listener := colleagueOf(client, manager, enums.RoleUser)
	client.Create(factories.UserWithRole(enums.RoleUser))

	listed := client.ActingAs(&manager).GetJSON("/api/users").AssertOK().JSON[[]shownUser]()
	if len(listed) != 3 {
		t.Fatalf("want the 3 users of the organization, got %d", len(listed))
	}

	for _, user := range listed {
		managesUser := user.ID == *listener.PublicID
		if user.Permissions.Edit != managesUser || user.Permissions.Delete != managesUser {
			t.Errorf("unexpected permissions on the %s: %+v", user.Role, user.Permissions)
		}

		if (user.SubsonicAPIKey != nil) != (user.ID == *manager.PublicID) {
			t.Errorf("only the viewer's own Subsonic key should show, not the %s's", user.Role)
		}
	}
}

func TestOnlyThoseWhoManageUsersListAndCreateThem(t *testing.T) {
	client := tests.LogIn(tests.New(t))

	client.GetJSON("/api/users").AssertForbidden().AssertJSONPath("message", "Forbidden")
	client.PostJSON("/api/users", newUserPayload("user")).AssertForbidden()
	client.AssertDatabaseMissing("users", db.Values{"email": "nova@koel.dev"})
}

func TestAnAdminCreatesAUserInTheirOrganization(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)

	client.ActingAs(&boss).PostJSON("/api/users", newUserPayload("user")).
		AssertCreated().
		AssertJSONPath("role", "user").
		AssertJSONPath("permissions.edit", true).
		AssertJSONMissingPath("preferences")

	created, err := model.Query[models.User]().WhereEq("email", "nova@koel.dev").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if created.OrganizationID != boss.OrganizationID || created.SubsonicAPIKey == nil {
		t.Fatal("the user should join the admin's organization with a Subsonic key")
	}

	if !hasPassword(t, client, created, newPassword) {
		t.Fatal("the password should be saved")
	}
}

func TestARoleMustExistBeOfferedAndBeManageable(t *testing.T) {
	for _, test := range []struct {
		name, role, message string
		creator             enums.Role
		isPlus              bool
	}{
		{"unknown", "owner", "The selected role is invalid.", enums.RoleAdmin, true},
		{"not offered", "manager", "Invalid role manager.", enums.RoleAdmin, false},
		{"above", "admin", "The role admin is not manageable by the current user's role manager.", enums.RoleManager, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := tests.New(t)
			if test.isPlus {
				client = tests.Plus(client)
			}
			creator := client.Create(factories.UserWithRole(test.creator))

			client.ActingAs(&creator).PostJSON("/api/users", newUserPayload(test.role)).
				AssertUnprocessable().
				AssertJSONPath("errors.role.0", test.message)
		})
	}
}

func TestAnAdminUpdatesAUser(t *testing.T) {
	client := tests.Plus(tests.New(t, tests.WithMailer))
	fake := mailtest.New(client)
	boss := admin(client)
	user := colleagueOf(client, boss, enums.RoleUser, func(user *models.User) {
		user.Email = "old@koel.dev"
		user.AvatarFile = new("avatar.webp")
	})
	if _, err := tokens.Issue(client.Context(), user, tokens.EveryAbility); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&boss).PutJSON("/api/users/"+*user.PublicID, map[string]string{
		"name": "Renamed", "email": "new@koel.dev", "password": newPassword, "role": "manager",
	}).AssertOK().AssertJSONPath("name", "Renamed").AssertJSONPath("role", "manager")

	updated := reloadedUser(t, client, user)
	if updated.Email != "new@koel.dev" || updated.AvatarFile == nil || !hasPassword(t, client, user, newPassword) {
		t.Fatalf("unexpected user %s with avatar %v", updated.Email, updated.AvatarFile)
	}
	assertRole(t, client, user, enums.RoleManager)
	client.AssertDatabaseCount("personal_access_tokens", 0)

	for _, address := range []string{"old@koel.dev", "new@koel.dev"} {
		fake.AssertQueued(func(_ mails.EmailChanged, sent mail.QueuedEmail) bool { return sent.HasTo(address) })
	}
	fake.AssertQueued(func(mails.PasswordChanged, mail.QueuedEmail) bool { return true })
}

func TestUpdatingAUserWithoutAPasswordKeepsItAndTheirSessions(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := colleagueOf(client, boss, enums.RoleUser)
	if _, err := tokens.Issue(client.Context(), user, tokens.EveryAbility); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&boss).PutJSON("/api/users/"+*user.PublicID, userPayload(user, enums.RoleUser)).AssertOK()

	if !hasPassword(t, client, user, factories.Password) {
		t.Fatal("the password should stay")
	}
	client.AssertDatabaseCount("personal_access_tokens", 1)
}

func TestUsersOutOfReachCannotBeUpdatedOrDeleted(t *testing.T) {
	for name, targetOf := range map[string]func(*laraveltest.Client, models.User) models.User{
		"oneself": func(_ *laraveltest.Client, manager models.User) models.User { return manager },
		"someone with a higher role": func(client *laraveltest.Client, manager models.User) models.User {
			return colleagueOf(client, manager, enums.RoleAdmin)
		},
		"someone of another organization": func(client *laraveltest.Client, _ models.User) models.User {
			return client.Create(factories.UserWithRole(enums.RoleUser))
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.Plus(tests.New(t))
			manager := client.Create(factories.UserWithRole(enums.RoleManager))
			target := targetOf(client, manager)
			client = client.ActingAs(&manager)

			client.PutJSON("/api/users/"+*target.PublicID, userPayload(target, enums.RoleUser)).AssertForbidden()
			client.DeleteJSON("/api/users/"+*target.PublicID, nil).AssertForbidden()

			if reloadedUser(t, client, target).DeletionRequestedAt != nil {
				t.Fatal("the user should stay")
			}
		})
	}
}

func TestAManagerCannotPromoteAUserToAdmin(t *testing.T) {
	client := tests.Plus(tests.New(t))
	manager := client.Create(factories.UserWithRole(enums.RoleManager))
	user := colleagueOf(client, manager, enums.RoleUser)

	client.ActingAs(&manager).PutJSON("/api/users/"+*user.PublicID, userPayload(user, enums.RoleAdmin)).
		AssertUnprocessable().
		AssertInvalid("role")
	assertRole(t, client, user, enums.RoleUser)
}

func TestAProspectCannotBeUpdated(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	prospect := colleagueOf(client, boss, enums.RoleUser, invitedAt(client.Now()))

	client.ActingAs(&boss).PutJSON("/api/users/"+*prospect.PublicID, userPayload(prospect, enums.RoleUser)).
		AssertForbidden().
		AssertJSONPath("message", "Cannot update a user prospect.")
}

func TestAnSSOUserKeepsTheirEmailAndAProxyUserTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithRole(enums.RoleUser), func(user *models.User) {
		user.SSOProvider = new(models.ReverseProxyProvider)
		user.SSOID = new("proxy-id")
	})
	email := user.Email

	err := users.Update(client.Context(), &user, users.UserUpdate{
		Name: "Renamed", Email: "other@koel.dev", Password: new(newPassword), Role: enums.RoleUser,
	})
	if err != nil {
		t.Fatal(err)
	}

	if updated := reloadedUser(t, client, user); updated.Email != email || updated.Name != "Renamed" {
		t.Fatalf("unexpected %s <%s>", updated.Name, updated.Email)
	}

	if !hasPassword(t, client, user, factories.Password) {
		t.Fatal("the password should stay")
	}
}

func TestADeletedUserIsSignedOutBeforeTheirDataGoes(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database"}))
	boss := admin(client)
	user := colleagueOf(client, boss, enums.RoleUser)
	song := client.Create(factories.Song)
	favorite(client, user, song)
	token, err := tokens.Issue(client.Context(), user, tokens.EveryAbility)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&boss).DeleteJSON("/api/users/"+*user.PublicID, nil).AssertNoContent()

	client.NewBrowser().WithToken(token).GetJSON("/api/me").AssertUnauthorized()
	client.PostJSON("/api/me", map[string]string{"email": user.Email, "password": factories.Password}).
		AssertUnauthorized()
	client.AssertModelExists(&user)

	client.Command("queue:work --stop-when-empty").AssertSuccessful()

	client.AssertModelMissing(&user)
	client.AssertDatabaseMissing("favorites", db.Values{"user_id": user.ID})
}

func TestDeletingAUserGivesTheirScannedSongsToAnAdminAndDeletesTheRest(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := colleagueOf(client, boss, enums.RoleUser)
	leaving := colleagueOf(client, boss, enums.RoleAdmin, func(leaving *models.User) {
		leaving.DeletionRequestedAt = new(client.Now())
	})
	own := func(song *models.Song) { song.OwnerID = &user.ID }
	scanned := client.Create(factories.Song, own)
	uploaded := client.Create(factories.Song, own, func(song *models.Song) {
		song.Storage = new(enums.S3Storage)
		song.Path = "s3://koel/song.mp3"
	})
	playlist := client.Create(factories.PlaylistOwnedBy(user))
	collaborated := client.Create(sharedPlaylist(boss, user))

	if err := users.Delete(client.Context(), user); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&user).AssertModelMissing(&uploaded).AssertModelMissing(&playlist).AssertModelExists(&collaborated)
	if heir := reloadedSong(t, client, scanned.ID).OwnerID; heir == nil || *heir != boss.ID {
		t.Fatalf("want the songs to go to admin %d, not %d who is leaving, got %v", boss.ID, leaving.ID, heir)
	}
}

func TestAnArtistTheHeirAlreadyHasIsMergedOnPlus(t *testing.T) {
	client := tests.Plus(tests.New(t))
	boss := admin(client)
	user := colleagueOf(client, boss, enums.RoleUser)
	listener := colleagueOf(client, boss, enums.RoleUser)
	artistOf := func(owner models.User) models.Artist {
		return client.Create(factories.Artist, func(artist *models.Artist) {
			artist.UserID = owner.ID
			artist.StoredName = "Queen"
		})
	}
	heirs, leavers := artistOf(boss), artistOf(user)
	song := songOn(client, albumBy(client, leavers, "Jazz"), leavers, func(song *models.Song) { song.OwnerID = &listener.ID })

	if err := users.Delete(client.Context(), user); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&leavers)
	if artistID := reloadedSong(t, client, song.ID).ArtistID; artistID == nil || *artistID != heirs.ID {
		t.Fatalf("want the song under the heir's artist, got %v", artistID)
	}
}

func TestPruningDeletesExpiredInvitationsAndIdleDemoAccounts(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"KOEL_DEMO": "true"}))
	longAgo := client.Now().Add(-8 * 24 * time.Hour)

	expired := client.Create(factories.User, invitedAt(longAgo))
	idle := client.Create(factories.User, demoUserSince(longAgo))
	pending := client.Create(factories.User, invitedAt(client.Now()))
	active := client.Create(factories.User, demoUserSince(longAgo))
	play(client, active, client.Create(factories.Song), 1)
	regular := client.Create(factories.User, func(user *models.User) { user.CreatedAt = &longAgo })

	if err := users.Prune(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&expired).AssertModelMissing(&idle)
	client.AssertModelExists(&pending).AssertModelExists(&active).AssertModelExists(&regular)
}

func TestPruningKeepsDemoAccountsOutsideDemoMode(t *testing.T) {
	client := tests.New(t)
	idle := client.Create(factories.User, demoUserSince(client.Now().Add(-8*24*time.Hour)))

	if err := users.Prune(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertModelExists(&idle)
}

func TestTheFirstUserOwnsTheOrganization(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	var created []models.User
	for _, email := range []string{"first@koel.dev", "second@koel.dev"} {
		user, err := users.Create(client.Context(), users.NewUser{
			Name: "Koel", Email: email, Password: newPassword, Role: enums.RoleUser,
		}, organization.ID)
		if err != nil {
			t.Fatal(err)
		}
		created = append(created, user)
	}

	client.AssertDatabaseHas("organizations", db.Values{"id": organization.ID, "owner_id": created[0].ID})
}

func invitedAt(at time.Time) func(*models.User) {
	return func(user *models.User) {
		user.InvitationToken = new(str.UUID())
		user.InvitedAt = &at
	}
}

func demoUserSince(at time.Time) func(*models.User) {
	return func(user *models.User) {
		name, _, _ := strings.Cut(user.Email, "@")
		user.Email = name + "@demo.koel.dev"
		user.CreatedAt = &at
	}
}

type rulesRefusingToManageUsers struct{ users.KoelRules }

func (rulesRefusingToManageUsers) ManagesUser(context.Context, models.User, enums.Role, models.User, enums.Role) (bool, error) {
	return false, nil
}

func TestTheAppsUserRulesDecideWhomAManagerManages(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).UserRules = rulesRefusingToManageUsers{}
	boss := admin(client)
	user := colleagueOf(client, boss, enums.RoleUser)
	client = client.ActingAs(&boss)

	client.GetJSON("/api/users").AssertOK().AssertJSONPath("1.permissions.edit", false)
	client.PutJSON("/api/users/"+*user.PublicID, userPayload(user, enums.RoleUser)).AssertForbidden()
}

func TestAUserIsFoundByTheirPublicIDInCapitals(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := colleagueOf(client, boss, enums.RoleUser)

	client.ActingAs(&boss).PutJSON("/api/users/"+strings.ToUpper(*user.PublicID), map[string]string{
		"name": "Renamed", "email": user.Email, "role": "user",
	}).AssertOK().AssertJSONPath("id", *user.PublicID)
}
