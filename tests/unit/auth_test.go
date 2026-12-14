package unit_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/web"

	koelconfig "app/config"
	"app/database/factories"
	"app/enums"
	"app/http/middleware"
	"app/models"
	"app/services/audiourls"
	"app/services/license"
	"app/services/sso"
	"app/services/twofactor"
	"app/tests"
)

const phpAppKey = "base64:a2tra2tra2tra2tra2tra2tra2tra2tra2tra2tra2s="

func TestTwoFactorSecretsPHPKoelStoredStillWork(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_KEY": phpAppKey}))
	user := client.Create(factories.User)

	_, err := db.Table("users").WhereEq("id", user.ID).Update(client.Context(), db.Values{
		"two_factor_secret":         "eyJpdiI6Ik5ONnpQeUxtbDRHRjNmeDJjY0hCZGc9PSIsInZhbHVlIjoiUFdhelpsSjJoemZUdllyalRnMUxqZ29DaFBoNXZjWHdPTm0yOENLTmcxQU15djFoWG5McWJERytjQXJzQzRZKyIsIm1hYyI6IjU0NWJjMGJjNTY4MTFmMzVmMjlhZTg5NjQ2NTBmZTVmODczMTY4NWY1MjZkYWQ4M2YwZjI1YmFjNzhkMzcwNGQiLCJ0YWciOiIifQ==",
		"two_factor_recovery_codes": "eyJpdiI6InFodkIyWlByYUNXMUJOYmpuSUwra2c9PSIsInZhbHVlIjoidWt5bGdpTTVJL1JjOVpKVlVJazFGdz09IiwibWFjIjoiMzdjZTBjMzRjZWM4NTc2NDhiMDYxNmVjMDk5YTgzNzY1NTc2NGUzNzc1M2JiOWNiNzk1MTgwZGY1OTYzYzE5MSIsInRhZyI6IiJ9",
	})
	if err != nil {
		t.Fatal(err)
	}

	stored, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}

	if stored.TwoFactorSecret.Value != "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP" {
		t.Fatalf("the secret reads as %q", stored.TwoFactorSecret.Value)
	}

	verified, err := twofactor.Verify(client.Context(), &stored, "abcd efgh")
	if err != nil || verified {
		t.Fatalf("a lowercase recovery code shouldn't match: %v", err)
	}

	verified, err = twofactor.Verify(client.Context(), &stored, "ABCDEFGH")
	if err != nil || !verified {
		t.Fatalf("the recovery code PHP Koel stored should work: %v", err)
	}
}

func TestAudioLinksPHPKoelSignedAreValidUntilTheyExpire(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_KEY": phpAppKey}))
	ctx := client.Context()
	signed := "expires=4102444800&user=public-1&signature=3bf535541914cb361dd525c5258c7c2a09d4648e8c93ec1b2168d95be47c8fb4"

	for query, valid := range map[string]bool{
		signed:                    true,
		signed + "&time=123":      true,
		"user=public-2&" + signed: false,
		"expires=4102444801&user=public-1&signature=3bf535541914cb361dd525c5258c7c2a09d4648e8c93ec1b2168d95be47c8fb4": false,
	} {
		if audiourls.HasValidRelativeSignature(ctx, &url.URL{Path: "/play/song-1", RawQuery: query}) != valid {
			t.Errorf("%s should be valid: %v", query, valid)
		}
	}

	rotated := tests.New(t, laraveltest.Env(map[string]string{"APP_KEY": "base64:" + strings.Repeat("A", 43) + "=", "APP_PREVIOUS_KEYS": phpAppKey}))
	if !audiourls.HasValidRelativeSignature(rotated.Context(), &url.URL{Path: "/play/song-1", RawQuery: signed}) {
		t.Error("a link signed with a previous key should stay valid")
	}

	link, err := audiourls.SignRelative(ctx, "/play/song-1", url.Values{"user": {"public-1"}}, 0)
	if err != nil {
		t.Fatal(err)
	}

	parsed, _ := url.Parse(link)
	if !audiourls.HasValidRelativeSignature(ctx, parsed) {
		t.Fatalf("a fresh link should be valid: %s", link)
	}

	client.Travel(31 * time.Minute)
	if audiourls.HasValidRelativeSignature(client.Context(), parsed) {
		t.Fatal("the link should expire half an hour after playback")
	}
}

func TestAProxyVouchesOnlyFromTheAllowList(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PROXY_AUTH_ALLOW_LIST": "10.0.0.0/24, 192.168.1.5"}))
	header := http.Header{"Remote-User": {"phan"}, "Remote-Preferred-Name": {"Phan An"}}

	for address, allowed := range map[string]bool{
		"10.0.0.7:4000":          true,
		"[::ffff:10.0.0.8]:4000": true,
		"192.168.1.5:4000":       true,
		"192.168.1.6:4000":       false,
	} {
		user, err := sso.ProxyAuthenticatedUser(client.Context(), address, header)
		if err != nil {
			t.Fatal(err)
		}

		if (user != nil) != allowed {
			t.Errorf("a request from %s should be allowed: %v", address, allowed)
		}
	}

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"email": "phan@reverse.proxy", "name": "Phan An", "sso_provider": sso.ReverseProxy})
}

func TestAProxyRequestWithoutTheUserHeaderLogsNoOneIn(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PROXY_AUTH_ALLOW_LIST": "10.0.0.0/24"}))

	user, err := sso.ProxyAuthenticatedUser(client.Context(), "10.0.0.7:4000", http.Header{})
	if err != nil || user != nil {
		t.Fatalf("no one should be logged in: %v", err)
	}
}

func TestARepeatedProxyUserHeaderNamesNoOne(t *testing.T) {
	header := http.Header{"Remote-User": {"visitor@koel.dev", "admin@koel.dev"}}

	if user := sso.UserOfProxyHeaders(header, koelconfig.SSO{ProxyAuthUserHeader: "remote-user"}); user != nil {
		t.Fatalf("got user %+v", user)
	}
}

func TestAnEmailIdentifierIsKeptAsTheEmailAndNamesTheUserWithoutAPreferredName(t *testing.T) {
	user := sso.UserOfProxyHeaders(http.Header{"Remote-User": {"phan@koel.dev"}}, koelconfig.SSO{
		ProxyAuthUserHeader:          "remote-user",
		ProxyAuthPreferredNameHeader: "remote-preferred-name",
	})

	if user.Email != "phan@koel.dev" || user.Name != "phan@koel.dev" {
		t.Fatalf("unexpected proxied user %+v", user)
	}
}

func TestAnExistingSSOUserKeepsTheirCustomAvatar(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User, func(user *models.User) { user.AvatarFile = new("custom.webp") })
	avatar := "https://example.com/avatar.png"

	user, err := sso.CreateOrUpdateUser(client.Context(), sso.User{Provider: sso.Google, ID: "google-1", Email: existing.Email, Name: "Phan", Avatar: &avatar}, enums.RoleUser)
	if err != nil {
		t.Fatal(err)
	}

	if user.ID != existing.ID {
		t.Fatal("the existing user should be linked")
	}

	client.AssertDatabaseHas("users", db.Values{"id": existing.ID, "avatar": "custom.webp", "sso_id": "google-1"})
}

func TestASignedAudioLinkForAnUnknownUserIsNotFound(t *testing.T) {
	client := tests.New(t)
	link, _ := audiourls.SignRelative(client.Context(), "/play/song-1", url.Values{"user": {"unknown"}}, 0)
	request := web.NewRequest(httptest.NewRequest(http.MethodGet, link, nil)).WithContext(client.Context())

	err := middleware.AudioTokens.Handle(request, func(*web.Request) *web.Response { return web.NoContent() }).Cause()

	if status, message := web.StatusOf(err), web.PublicMessage(request, err); status != http.StatusNotFound || message != "No query results for model `User`." {
		t.Fatalf("got %d %q", status, message)
	}
}

func TestANewSSOUserCannotGetARoleOnlyKoelPlusOffers(t *testing.T) {
	client := tests.New(t)

	_, err := sso.CreateOrUpdateUser(client.Context(), sso.User{Provider: sso.Google, ID: "google-2", Email: "phan@koel.dev", Name: "Phan"}, enums.RoleManager)

	if !errors.Is(err, license.ErrPlusRequired) {
		t.Fatalf("got %v", err)
	}

	client.AssertDatabaseCount("users", 0)
}

func TestASignUpThatFailsHalfwayLeavesNoUser(t *testing.T) {
	client := tests.New(t)
	if _, err := model.Query[models.Role]().WhereEq("name", string(enums.RoleUser)).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	if _, err := sso.CreateOrUpdateUser(client.Context(), sso.User{Provider: sso.Google, ID: "google-3", Email: "phan@koel.dev", Name: "Phan"}, enums.RoleUser); err == nil {
		t.Fatal("the sign-up should fail without the role")
	}

	client.AssertDatabaseCount("users", 0)
}
