package feature_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sync/atomic"
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/services/settings"
	"app/services/sso"
	"app/tests"
)

func newSSOClient(t *testing.T, issuer string) *laraveltest.Client {
	return tests.Plus(tests.New(t, laraveltest.Env(map[string]string{
		"SSO_GOOGLE_CLIENT_ID":     "google-client",
		"SSO_GOOGLE_CLIENT_SECRET": "google-secret",
		"SSO_GOOGLE_HOSTED_DOMAIN": "koel.dev",
		"SSO_OIDC_ISSUER":          issuer,
		"SSO_OIDC_CLIENT_ID":       "oidc-client",
		"SSO_OIDC_CLIENT_SECRET":   "oidc-secret",
	})))
}

func newOpenIDConnectServer(t *testing.T, failingDiscoveries int32) (string, *atomic.Int32) {
	t.Helper()

	const issuer = "http://id.koel.test/realms/koel"
	discoveries := new(atomic.Int32)

	transport := new(http.Transport)
	transport.RegisterProtocol("http", respondingTransport(func(request *http.Request) (int, string) {
		switch request.URL.String() {
		case issuer + "/.well-known/openid-configuration":
			if discoveries.Add(1) <= failingDiscoveries {
				return http.StatusServiceUnavailable, ""
			}

			return http.StatusOK, fmt.Sprintf(`{"issuer":"%[1]s","authorization_endpoint":"%[1]s/authorize","token_endpoint":"%[1]s/token","userinfo_endpoint":"%[1]s/userinfo"}`, issuer)
		case issuer + "/token":
			if request.FormValue("code") != "oidc-code" || request.FormValue("code_verifier") == "" {
				return http.StatusBadRequest, ""
			}

			return http.StatusOK, `{"access_token":"oidc-token","token_type":"Bearer"}`
		case issuer + "/userinfo":
			if request.Header.Get("Authorization") != "Bearer oidc-token" {
				return http.StatusUnauthorized, ""
			}

			return http.StatusOK, `{"sub":"oidc-789","preferred_username":"phan","name":" ","email":"phan@koel.dev","email_verified":true}`
		default:
			return http.StatusNotFound, ""
		}
	}))

	original := http.DefaultTransport
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = original })

	return issuer, discoveries
}

func TestAGoogleWorkspaceUserSignsUp(t *testing.T) {
	client := newSSOClient(t, "https://id.koel.test")
	google := client.FakeSocial(social.Google, &social.Profile{
		ID:            "google-123",
		Name:          "Phan",
		Email:         "phan@koel.dev",
		EmailVerified: true,
		Raw:           map[string]any{"hd": "koel.dev"},
	})

	google.WithoutRedirects().Get("/auth/google/redirect").AssertRedirectContains("google")

	google.Get("/auth/google/callback").
		AssertOK().
		AssertSee("window.opener.postMessage").
		AssertSee("audio-token")

	client.AssertDatabaseHas("users", db.Values{"email": "phan@koel.dev", "sso_id": "google-123", "sso_provider": sso.Google})

	user, _ := model.Query[models.User]().First(client.Context())
	organization, _ := model.Find[models.Organization](client.Context(), user.OrganizationID)
	if organization.OwnerID == nil || *organization.OwnerID != user.ID {
		t.Fatal("the first user should own the organization")
	}
}

func TestAVisitorSeesAndJoinsTheVisitedOrganization(t *testing.T) {
	client := newSSOClient(t, "https://id.koel.test")
	visited := client.Create(factories.Organization)
	if err := settings.UpdateBranding(client.Context(), visited.ID, settings.Branding{Name: "Little Bird"}); err != nil {
		t.Fatal(err)
	}

	services.From(client.Context()).VisitedOrganization = func(context.Context) (models.Organization, error) {
		return visited, nil
	}

	client.Get("/manifest.json").AssertJSONPath("name", "Little Bird")

	client.FakeSocial(social.Google, &social.Profile{ID: "google-123", Email: "phan@koel.dev", EmailVerified: true, Raw: map[string]any{"hd": "koel.dev"}}).
		Get("/auth/google/callback").
		AssertOK()

	client.AssertDatabaseHas("users", db.Values{"email": "phan@koel.dev", "organization_id": visited.ID})
}

func TestAGoogleAccountOutsideTheHostedDomainIsRefused(t *testing.T) {
	client := newSSOClient(t, "https://id.koel.test")

	client.FakeSocial(social.Google, &social.Profile{ID: "google-456", Email: "someone@gmail.com", EmailVerified: true}).
		Get("/auth/google/callback").
		AssertForbidden()

	client.AssertDatabaseCount("users", 0)
}

func TestTheFirstOpenIDConnectLoginReadsTheDiscoveryDocument(t *testing.T) {
	issuer, discoveries := newOpenIDConnectServer(t, 0)
	client := newSSOClient(t, issuer)

	if discoveries.Load() != 0 {
		t.Fatal("the discovery document should wait for a login")
	}

	client.WithoutRedirects().Get("/auth/oidc/redirect").AssertRedirectContains(issuer + "/authorize")
	client.WithoutRedirects().Get("/auth/oidc/redirect").AssertRedirectContains(issuer + "/authorize")

	if discoveries.Load() != 1 {
		t.Fatalf("the discovery document was read %d times", discoveries.Load())
	}
}

func TestAFailedOpenIDConnectDiscoveryIsRetriedOnTheNextLogin(t *testing.T) {
	issuer, discoveries := newOpenIDConnectServer(t, 1)
	client := newSSOClient(t, issuer)

	client.WithoutRedirects().Get("/auth/oidc/redirect").AssertServerError()
	client.WithoutRedirects().Get("/auth/oidc/redirect").AssertRedirectContains(issuer + "/authorize")

	if discoveries.Load() != 2 {
		t.Fatalf("the discovery document was read %d times", discoveries.Load())
	}
}

func TestAnOpenIDConnectUserSignsUpNamedAfterTheFirstFilledClaim(t *testing.T) {
	issuer, _ := newOpenIDConnectServer(t, 0)
	client := newSSOClient(t, issuer)

	authorization, err := url.Parse(client.WithoutRedirects().Get("/auth/oidc/redirect").Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/auth/oidc/callback?code=oidc-code&state=" + url.QueryEscape(authorization.Query().Get("state"))).
		AssertOK().
		AssertSee("audio-token")

	client.AssertDatabaseHas("users", db.Values{"email": "phan@koel.dev", "name": "phan", "sso_id": "oidc-789", "sso_provider": sso.OpenIDConnect})
}

func TestAnOpenIDConnectCallbackWithAnotherStateIsRefused(t *testing.T) {
	issuer, _ := newOpenIDConnectServer(t, 0)
	client := newSSOClient(t, issuer)

	client.WithoutRedirects().Get("/auth/oidc/redirect").AssertRedirectContains(issuer + "/authorize")
	client.Get("/auth/oidc/callback?code=oidc-code&state=attacker-state").AssertForbidden()

	client.AssertDatabaseCount("users", 0)
}

func TestAnSSOLoginLinksTheAccountWithThatEmail(t *testing.T) {
	client := newSSOClient(t, "https://id.koel.test")
	existing := client.Create(factories.User, func(user *models.User) { user.Email = "phan@koel.dev" })

	client.FakeSocial(social.Google, &social.Profile{ID: "google-789", Email: "phan@koel.dev", EmailVerified: true, Raw: map[string]any{"hd": "koel.dev"}}).
		Get("/auth/google/callback").
		AssertOK()

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"id": existing.ID, "sso_id": "google-789", "sso_provider": sso.Google})
}

func TestAnSSOLoginAsksForTheTwoFactorCode(t *testing.T) {
	client := newSSOClient(t, "https://id.koel.test")
	client.Create(factories.User.State(factories.WithTwoFactor(twoFactorSecret)), func(user *models.User) { user.Email = "phan@koel.dev" })

	client.FakeSocial(social.Google, &social.Profile{ID: "google-789", Email: "phan@koel.dev", EmailVerified: true, Raw: map[string]any{"hd": "koel.dev"}}).
		Get("/auth/google/callback").
		AssertOK().
		AssertSee("login_token").
		AssertDontSee("audio-token")
}

func TestAnUnverifiedEmailAddressIsRefused(t *testing.T) {
	client := newSSOClient(t, "https://id.koel.test")

	client.FakeSocial(social.Google, &social.Profile{ID: "google-789", Email: "phan@koel.dev", Raw: map[string]any{"hd": "koel.dev"}}).
		Get("/auth/google/callback").
		AssertForbidden()
}

func TestSSOLoginsNeedKoelPlus(t *testing.T) {
	community := tests.New(t, laraveltest.Env(map[string]string{
		"SSO_GOOGLE_CLIENT_ID":     "google-client",
		"SSO_GOOGLE_CLIENT_SECRET": "google-secret",
		"SSO_GOOGLE_HOSTED_DOMAIN": "koel.dev",
	}))

	community.FakeSocial(social.Google, &social.Profile{ID: "google-123", Email: "phan@koel.dev", EmailVerified: true, Raw: map[string]any{"hd": "koel.dev"}}).
		Get("/auth/google/callback").
		AssertNotFound()
}
