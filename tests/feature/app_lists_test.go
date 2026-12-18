package feature_test

import (
	"context"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/database/factories"
	"app/http/handlers/initialdata"
	koellisteners "app/listeners"
	"app/mails"
	"app/models"
	"app/resources"
	"app/services/emailchange"
	"app/services/invitations"
	"app/services/login"
	"app/services/pages"
	"app/services/statistics"
	"app/support"
	"app/tests"
)

func TestTheAppAddsAndBlanksInitialData(t *testing.T) {
	client := tests.LogIn(tests.New(t, tests.Registering(func(app *laravel.Registrar) {
		steps := initialdata.Steps()
		steps.InsertAfter("settings", support.Named[initialdata.Step]{
			Name: "plan",
			Value: func(_ context.Context, _ resources.View, data *resources.InitialDataResource) error {
				data.ExtraFields["plan"] = "family"
				data.LatestVersion = ""

				return nil
			},
		})
		app.Services(&steps)
	})))

	client.GetJSON("/api/data").AssertOK().AssertJSONPath("plan", "family").AssertJSONPath("latest_version", "")
}

func TestTheAppAddsAndBlanksTheUsersOwnData(t *testing.T) {
	client := tests.LogIn(tests.New(t, tests.Registering(func(app *laravel.Registrar) {
		steps := resources.CurrentUserSteps()
		steps.Append(support.Named[resources.CurrentUserStep]{
			Name: "acting",
			Value: func(_ context.Context, _ models.User, _ resources.View, resource *resources.UserResource) error {
				resource.ExtraFields["acting"] = true
				resource.SubsonicAPIKey = nil

				return nil
			},
		})
		app.Services(&steps)
	})))

	client.GetJSON("/api/me").AssertOK().AssertJSONPath("acting", true).AssertJSONPath("subsonic_api_key", nil)
}

func TestTheAppRemovesALibraryFigure(t *testing.T) {
	client := tests.LogIn(tests.New(t, tests.Registering(func(app *laravel.Registrar) {
		figures := statistics.LibraryFigures()
		figures.Remove("albums")
		app.Services(&figures)
	})))

	client.GetJSON("/api/me/library-statistics").AssertOK().AssertJSONPath("1.key", "artists")
}

func TestTheAppChangesThePageShell(t *testing.T) {
	client := tests.New(t, tests.Registering(func(app *laravel.Registrar) {
		steps := pages.ShellSteps()
		steps.InsertBefore("branding", support.Named[pages.ShellStep]{
			Name: "demo",
			Value: func(_ *web.Request, shell *pages.Shell) error {
				shell.Koel.IsDemo = true
				shell.Koel.ExtraFields["plan"] = "family"

				return nil
			},
		})
		app.Services(&steps)
	}))

	client.Get("/remote").AssertOK().AssertSeeHTML(`"is_demo":true`).AssertSeeHTML(`"plan":"family"`)
}

func TestTheAppRewritesMailLinks(t *testing.T) {
	tracked := func(_ context.Context, link string, _ models.User) (string, error) {
		return link + "?from=mail", nil
	}
	change := newEmailChange(t, tests.Registering(func(app *laravel.Registrar) {
		invitationLinks := invitations.Links()
		invitationLinks.Append(support.Named[invitations.Link]{Name: "tracked", Value: tracked})
		resetLinks := login.PasswordResetLinks()
		resetLinks.Append(support.Named[login.PasswordResetLink]{Name: "tracked", Value: tracked})
		confirmationLinks := emailchange.Links()
		confirmationLinks.Append(support.Named[emailchange.Link]{Name: "tracked", Value: tracked})

		app.Services(&invitationLinks)
		app.Services(&resetLinks)
		app.Services(&confirmationLinks)
	}))

	change.request("new@koel.dev")
	change.client.PostJSON("/api/forgot-password", map[string]string{"email": change.user.Email}).AssertNoContent()
	boss := admin(change.client)
	change.client.ActingAs(&boss).
		PostJSON("/api/invitations", map[string]any{"emails": []string{"invited@koel.dev"}, "role": "user"}).
		AssertOK()

	for _, link := range []string{
		change.mails.Queued[mails.ConfirmEmailChange]()[0].Mailable.URL,
		change.mails.Queued[mails.ResetPassword]()[0].Mailable.URL,
		change.mails.Queued[mails.UserInvite]()[0].Mailable.URL,
	} {
		if !strings.HasPrefix(link, "https://music.example.com/") || !strings.HasSuffix(link, "?from=mail") {
			t.Errorf("the link %s isn't the app's", link)
		}
	}
}

func TestTheAppReplacesAListener(t *testing.T) {
	var deleted []models.Playlist
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		all := koellisteners.All()
		all.Replace("delete-cover-of-deleted-playlist", laravel.Listen(
			func(_ context.Context, event model.Deleted[models.Playlist]) error {
				deleted = append(deleted, event.Model)

				return nil
			},
		))
		options.Listeners = all.Values()
	}))
	user := client.Create(factories.User)
	playlist := client.Create(factories.PlaylistOwnedBy(user))

	if err := model.Delete(client.Context(), &playlist); err != nil {
		t.Fatal(err)
	}

	if len(deleted) != 1 || deleted[0].ID != playlist.ID {
		t.Errorf("the app's listener heard of %d deleted playlists", len(deleted))
	}
}
