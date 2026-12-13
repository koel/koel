package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/config"
	"app/database/factories"
	"app/models"
	"app/services/settings"
	"app/services/version"
	"app/tests"
)

func brandingOf(t *testing.T, client *laraveltest.Client, user models.User) settings.Branding {
	t.Helper()

	branding, err := settings.BrandingOf(client.Context(), user.OrganizationID)
	if err != nil {
		t.Fatal(err)
	}

	return branding
}

func TestAnAdminSetsTheOrganizationsBranding(t *testing.T) {
	client := tests.Plus(newImageClient(t))
	boss := admin(client)
	client.ActingAs(&boss).PutJSON("/api/settings/branding", map[string]any{
		"name": "Little Bird", "logo": pngDataURI(), "cover": pngDataURI(),
	}).AssertNoContent()

	first := brandingOf(t, client, boss)
	if first.Name != "Little Bird" || first.Logo == nil || !strings.HasPrefix(*first.Logo, "http") {
		t.Fatalf("unexpected branding %+v", first)
	}

	client.ActingAs(&boss).PutJSON("/api/settings/branding", map[string]any{
		"name": "Big Bird", "logo": *first.Logo, "cover": nil,
	}).AssertNoContent()

	second := brandingOf(t, client, boss)
	if second.Name != "Big Bird" || second.Logo == nil || *second.Logo != *first.Logo || second.Cover != nil {
		t.Fatalf("the logo should stay and the cover go, got %+v", second)
	}

	if outsider := client.Create(factories.User); brandingOf(t, client, outsider).Name == "Big Bird" {
		t.Fatal("another organization keeps its own branding")
	}
}

func newImageClient(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.FakeDisk("images"))
}

func TestBrandingRefusesAnImageOfAnotherSite(t *testing.T) {
	client := tests.Plus(newImageClient(t))
	boss := admin(client)

	client.ActingAs(&boss).PutJSON("/api/settings/branding", map[string]any{
		"name": "Little Bird", "logo": "https://example.com/logo.png",
	}).AssertUnprocessable().AssertInvalid("logo")
}

func TestOnlyWhoManagesSettingsChangesThem(t *testing.T) {
	client := tests.LogIn(tests.Plus(tests.New(t)))

	client.PutJSON("/api/settings/branding", map[string]any{"name": "Little Bird"}).AssertForbidden()
	client.PutJSON("/api/settings/branding", nil).AssertUnprocessable().AssertInvalid("name")
	client.PutJSON("/api/settings/youtube", map[string]any{"api_key": "secret"}).AssertForbidden()
	client.PutJSON("/api/settings/youtube", map[string]any{"api_key": strings.Repeat("x", 501)}).
		AssertUnprocessable().
		AssertInvalid("api_key")
	client.AssertDatabaseMissing("settings", db.Values{"key": "branding"})
}

func TestTheCommunityEditionKeepsTheDefaultBranding(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	client.Create(factories.Setting, setting("branding", `{"name":"Little Bird"}`),
		func(setting *models.Setting) { setting.OrganizationID = &boss.OrganizationID })

	client.ActingAs(&boss).PutJSON("/api/settings/branding", map[string]any{"name": "Big Bird"}).AssertNotFound()

	if name := brandingOf(t, client, boss).Name; name == "Little Bird" || name == "Big Bird" {
		t.Fatalf("unexpected name %s", name)
	}
}

func TestAnAdminSetsAndRemovesTheYouTubeAPIKey(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	client = client.ActingAs(&boss)

	client.PutJSON("/api/settings/youtube", map[string]any{"api_key": "secret"}).
		AssertOK().
		AssertExactJSON(map[string]bool{"has_api_key": true, "enabled": true})
	client.AssertDatabaseMissing("settings", db.Values{"key": "youtube_api_key", "value": `"secret"`})
	client.GetJSON("/api/data").
		AssertJSONPath("settings.youtube.has_api_key", true).
		AssertJSONPath("uses_you_tube", true)

	client.PutJSON("/api/settings/youtube", map[string]any{"api_key": nil}).
		AssertOK().
		AssertExactJSON(map[string]bool{"has_api_key": false, "enabled": false})
}

func TestAnInstallWideYouTubeKeyIsNotShownAsStored(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"YOUTUBE_API_KEY": "install-wide"}))
	boss := admin(client)

	client.ActingAs(&boss).GetJSON("/api/data").
		AssertJSONPath("settings.youtube.has_api_key", false).
		AssertJSONPath("uses_you_tube", true)
}

func TestOnlyWhoManagesSettingsIsToldAboutANewVersion(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)

	client.ActingAs(&boss).GetJSON("/api/data").AssertJSONPath("latest_version", tests.LatestVersion)
	tests.LogIn(client).GetJSON("/api/data").
		AssertJSONPath("latest_version", config.Version).
		AssertJSONMissingPath("settings.youtube")
}

func TestTheLatestVersionIsTheNewestTagCheckedOnce(t *testing.T) {
	for name, test := range map[string]struct {
		answer httpclienttest.Answer
		want   string
	}{
		"newest tag":  {httpclienttest.JSON([]map[string]string{{"name": "v99.1.0"}, {"name": "v99.0.0"}}), "v99.1.0"},
		"no answer":   {httpclienttest.FailedConnection(), config.Version},
		"rate limit":  {httpclienttest.Status(403), config.Version},
		"not a list":  {httpclienttest.Text("<html>"), config.Version},
		"without tag": {httpclienttest.JSON([]string{}), config.Version},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			fake := httpclienttest.New(client).Respond("api.github.com/repos/koel/koel/tags", test.answer)
			if err := cache.Forget(client.Context(), version.LatestCacheKey); err != nil {
				t.Fatal(err)
			}

			for range 2 {
				if latest, err := version.Latest(client.Context()); latest != test.want || err != nil {
					t.Fatalf("want %s, got %s (%v)", test.want, latest, err)
				}
			}
			fake.AssertSentCount(1)
		})
	}
}
