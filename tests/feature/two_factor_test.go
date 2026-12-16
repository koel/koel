package feature_test

import (
	"net/http"
	"testing"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

const twoFactorSecret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"

func currentCode(t *testing.T, client *laraveltest.Client, secret string) string {
	code, err := totp.GenerateCode(secret, client.Now())
	if err != nil {
		t.Fatal(err)
	}

	return code
}

func startTwoFactorChallenge(client *laraveltest.Client, user models.User) string {
	return client.PostJSON("/api/me", map[string]string{"email": user.Email, "password": factories.Password}).
		AssertOK().
		AssertJSON(map[string]any{"two_factor": true}).
		AssertJSONMissingPath("token").
		JSON[map[string]any]()["login_token"].(string)
}

func TestATwoFactorUserLogsInWithACode(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.WithTwoFactor(twoFactorSecret)))
	loginToken := startTwoFactorChallenge(client, user)

	client.PostJSON("/api/me/two-factor-challenge", map[string]string{"login_token": loginToken, "code": "000000x"}).
		AssertUnauthorized()

	client.PostJSON("/api/me/two-factor-challenge", map[string]string{"login_token": loginToken, "code": currentCode(t, client, twoFactorSecret)}).
		AssertOK().
		AssertJSONStructure([]any{"token", "audio-token"})

	client.PostJSON("/api/me/two-factor-challenge", map[string]string{"login_token": loginToken, "code": currentCode(t, client, twoFactorSecret)}).
		AssertUnauthorized()
}

func TestARecoveryCodeWorksOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.WithTwoFactor(twoFactorSecret, "ABCD EFGH")))

	for _, status := range []int{http.StatusOK, http.StatusUnauthorized} {
		loginToken := startTwoFactorChallenge(client, user)

		client.PostJSON("/api/me/two-factor-challenge", map[string]string{"login_token": loginToken, "code": "abcdefgh"}).
			AssertUnauthorized()

		client.PostJSON("/api/me/two-factor-challenge", map[string]string{"login_token": loginToken, "code": "ABCDEFGH"}).
			AssertStatus(status)
	}
}

func TestTooManyWrongCodesStopTheTwoFactorChallenge(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.WithTwoFactor(twoFactorSecret)))
	loginToken := startTwoFactorChallenge(client, user)

	for range 5 {
		client.PostJSON("/api/me/two-factor-challenge", map[string]string{"login_token": loginToken, "code": "000000x"}).
			AssertUnauthorized()
	}

	client.PostJSON("/api/me/two-factor-challenge", map[string]string{"login_token": loginToken, "code": currentCode(t, client, twoFactorSecret)}).
		AssertTooManyRequests().
		AssertHeaderPresent("Retry-After")
}

func TestTooManyWrongCodesKeepTwoFactorLoginOn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.WithTwoFactor(twoFactorSecret)))

	for range 5 {
		client.ActingAs(&user).DeleteJSON("/api/me/two-factor", map[string]string{"code": "000000x"}).AssertUnprocessable()
	}

	client.ActingAs(&user).DeleteJSON("/api/me/two-factor", map[string]string{"code": currentCode(t, client, twoFactorSecret)}).
		AssertTooManyRequests()

	stillOn, _ := model.Find[models.User](client.Context(), user.ID)
	if !stillOn.HasTwoFactorEnabled() {
		t.Fatal("two-factor login should stay on")
	}
}

func TestARightCodeForgivesTheWrongOnes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.WithTwoFactor(twoFactorSecret)))

	for range 2 {
		for range 4 {
			client.ActingAs(&user).PostJSON("/api/me/two-factor/recovery-codes", map[string]string{"code": "000000x"}).
				AssertUnprocessable()
		}

		client.ActingAs(&user).PostJSON("/api/me/two-factor/recovery-codes", map[string]string{"code": currentCode(t, client, twoFactorSecret)}).
			AssertOK()
	}
}

func TestEnrollingGivesAProvisioningURIAndConfirmingTurnsItOn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	uri := client.ActingAs(&user).PostJSON("/api/me/two-factor", nil).AssertOK().JSON[map[string]string]()["provisioning_uri"]
	key, err := otp.NewKeyFromURL(uri)
	if err != nil || key.AccountName() != user.Email {
		t.Fatalf("unexpected provisioning URI %s", uri)
	}

	enrolled, _ := model.Find[models.User](client.Context(), user.ID)
	if enrolled.TwoFactorSecret == nil || enrolled.TwoFactorRecoveryCodes != nil || enrolled.HasTwoFactorEnabled() {
		t.Fatal("enrolling should store an unconfirmed secret without recovery codes")
	}

	secret := key.Secret()

	client.ActingAs(&enrolled).PostJSON("/api/me/two-factor/confirm", map[string]string{"code": "123"}).
		AssertUnprocessable().
		AssertJSON(map[string]string{"message": "Invalid code."})

	client.ActingAs(&enrolled).PostJSON("/api/me/two-factor/confirm", map[string]string{"code": currentCode(t, client, secret)}).
		AssertOK().
		AssertJSONCount("recovery_codes", 8)

	confirmed, _ := model.Find[models.User](client.Context(), user.ID)
	if !confirmed.HasTwoFactorEnabled() {
		t.Fatal("confirming should turn two-factor login on")
	}

	client.ActingAs(&confirmed).PostJSON("/api/me/two-factor", nil).AssertUnprocessable()
}

func TestTurningTwoFactorOnAndOffEmailsTheUser(t *testing.T) {
	client := tests.New(t, tests.WithMailer)
	fake := mailtest.New(client)
	user := client.Create(factories.User.State(factories.WithTwoFactor(twoFactorSecret)))

	client.ActingAs(&user).DeleteJSON("/api/me/two-factor", map[string]string{"code": currentCode(t, client, twoFactorSecret)}).
		AssertNoContent()

	fake.AssertQueued(func(_ mails.TwoFactorDisabled, queued mail.QueuedEmail) bool {
		return queued.To[0].Email == user.Email
	})

	disabled, _ := model.Find[models.User](client.Context(), user.ID)
	if disabled.HasTwoFactorEnabled() {
		t.Fatal("two-factor login should be off")
	}
}

func TestRegeneratingRecoveryCodesReplacesThem(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.WithTwoFactor(twoFactorSecret, "ABCD EFGH")))

	client.ActingAs(&user).PostJSON("/api/me/two-factor/recovery-codes", map[string]string{"code": currentCode(t, client, twoFactorSecret)}).
		AssertOK().
		AssertJSONCount("recovery_codes", 8)

	regenerated, _ := model.Find[models.User](client.Context(), user.ID)
	if codes := regenerated.TwoFactorRecoveryCodes.Value; len(codes) != 8 || codes[0] == "ABCD EFGH" {
		t.Fatalf("unexpected recovery codes %v", codes)
	}
}

func TestTwoFactorSetupIsOffInDemo(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"KOEL_DEMO": "true"}))

	tests.LogIn(client).PostJSON("/api/me/two-factor", nil).AssertForbidden()
}
