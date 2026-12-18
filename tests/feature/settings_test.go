package feature_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/config"
	"app/database/factories"
	"app/enums"
	"app/models"
	"app/services"
	"app/services/settings"
	"app/services/users"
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

func TestAnAdminSetsUpTheAssistantWithAKeyThatStaysOnTheServer(t *testing.T) {
	client := tests.Plus(tests.New(t))
	boss := admin(client)
	client = client.ActingAs(&boss)
	client.GetJSON("/api/data").
		AssertJSONPath("uses_ai", false).
		AssertJSONPath("settings.ai.enabled", false).
		AssertJSONPath("settings.ai.provider", nil)

	stored := map[string]any{"enabled": true, "provider": "anthropic", "has_api_key": true}
	client.PutJSON("/api/settings/ai", map[string]any{"enabled": true, "provider": "anthropic", "api_key": labKey}).
		AssertOK().
		AssertExactJSON(stored)
	client.PutJSON("/api/settings/ai", map[string]any{"enabled": true, "provider": "anthropic"}).AssertOK().AssertExactJSON(stored)

	data := client.GetJSON("/api/data").AssertJSONPath("uses_ai", true).AssertJSONPath("settings.ai.has_api_key", true)
	if strings.Contains(data.Body, labKey) {
		t.Error("the browser got the key")
	}
	rows, err := model.Query[models.Setting]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fmt.Sprint(rows), labKey) {
		t.Error("the key is stored as plain text")
	}

	client.PutJSON("/api/settings/ai", map[string]any{"enabled": true, "provider": "openai"}).
		AssertUnprocessable().
		AssertInvalid("api_key")
	client.PutJSON("/api/settings/ai", map[string]any{"enabled": false, "provider": "openai"}).
		AssertExactJSON(map[string]any{"enabled": false, "provider": "openai", "has_api_key": false})
	client.GetJSON("/api/data").AssertJSONPath("uses_ai", false)
}

func TestOnlyWhoManagesSettingsSetsUpTheAssistant(t *testing.T) {
	client := tests.Plus(tests.New(t))
	member := client.Create(factories.UserWithRole(enums.RoleUser))

	client.ActingAs(&member).
		PutJSON("/api/settings/ai", map[string]any{"enabled": true, "provider": "openai", "api_key": labKey}).
		AssertForbidden()
	client.ActingAs(&member).GetJSON("/api/data").AssertJSONMissingPath("settings.ai")
}

type rulesOnManagingSettings struct {
	users.KoelRules
	managesSettings bool
}

func (rules rulesOnManagingSettings) ManagesSettings(context.Context, models.User) (bool, error) {
	return rules.managesSettings, nil
}

func abilitiesInInitialData(t *testing.T, client *laraveltest.Client) []string {
	t.Helper()

	return client.GetJSON("/api/data").AssertOK().JSON[struct {
		CurrentUser struct {
			Abilities []string `json:"abilities"`
		} `json:"current_user"`
	}]().CurrentUser.Abilities
}

func TestTheAppsUserRulesDecideWhoManagesTheSettings(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).UserRules = rulesOnManagingSettings{managesSettings: false}
	boss := admin(client)
	client = client.ActingAs(&boss)

	client.PutJSON("/api/settings/youtube", map[string]any{"api_key": "secret"}).AssertForbidden()
	client.PostJSON("/api/licenses/activate", map[string]string{"key": "any"}).AssertForbidden()
	client.GetJSON("/api/data").AssertJSONMissingPath("settings.youtube")

	if abilities := abilitiesInInitialData(t, client); slices.Contains(abilities, string(enums.ManageSettings)) {
		t.Fatalf("the abilities %v should leave out managing the settings", abilities)
	}
}

func TestTheAppsUserRulesCanLetAPlainUserManageTheSettings(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).UserRules = rulesOnManagingSettings{managesSettings: true}
	client = tests.LogIn(client)

	client.PutJSON("/api/settings/youtube", map[string]any{"api_key": "secret"}).AssertOK()
	client.GetJSON("/api/data").AssertJSONPath("settings.youtube.has_api_key", true)

	if abilities := abilitiesInInitialData(t, client); !slices.Contains(abilities, string(enums.ManageSettings)) {
		t.Fatalf("the abilities %v should include managing the settings", abilities)
	}
}
