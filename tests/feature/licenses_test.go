package feature_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/enums"
	"app/models"
	"app/services"
	"app/services/license"
	"app/tests"
)

const (
	licenseKey      = "38b1460a-5104-4067-a91d-77b872934d51"
	activateURL     = "licenses.koel.dev/v1/licenses/activate"
	validateURL     = "licenses.koel.dev/v1/licenses/validate"
	deactivateURL   = "licenses.koel.dev/v1/licenses/deactivate"
	licenseInstance = "47596ad9-a811-4ebf-ac8a-03fc7b6d2a17"
)

func licenseAnswer(storeID int) map[string]any {
	return map[string]any{
		"license_key": map[string]any{"key": licenseKey, "created_at": "2021-03-25 11:10:18", "expires_at": nil},
		"instance":    map[string]any{"id": licenseInstance, "name": "Koel Plus", "created_at": "2021-04-06 14:08:46"},
		"meta": map[string]any{
			"store_id": storeID, "customer_id": 6,
			"customer_name": "Luke Skywalker", "customer_email": "luke@skywalker.com",
		},
	}
}

func newLicenseClient(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	client := tests.New(t)
	fake := httpclienttest.New(client).
		PreventStrayRequests().
		Respond(activateURL, httpclienttest.JSON(licenseAnswer(62685)))

	return client, fake
}

func activateLicense(t *testing.T, client *laraveltest.Client) models.License {
	t.Helper()

	activated, err := license.Activate(client.Context(), licenseKey)
	if err != nil {
		t.Fatal(err)
	}

	return activated
}

func assertLicenseStatus(t *testing.T, client *laraveltest.Client, want enums.LicenseStatus) {
	t.Helper()

	status, err := license.FreshStatus(client.Context())
	if err != nil || status.Kind != want {
		t.Fatalf("want the license to be %s, got %s (%v)", want, status.Kind, err)
	}
}

func TestAnAdminActivatesALicense(t *testing.T) {
	client, fake := newLicenseClient(t)
	boss := admin(client)
	client = client.ActingAs(&boss)

	client.GetJSON("/api/themes").AssertNotFound()
	client.PostJSON("/api/licenses/activate", map[string]string{"key": licenseKey}).AssertNoContent()
	client.GetJSON("/api/themes").AssertOK()

	client.GetJSON("/api/data").
		AssertOK().
		AssertJSONPath("koel_plus.active", true).
		AssertJSONPath("koel_plus.short_key", "****-77b872934d51").
		AssertJSONPath("koel_plus.customer_email", "luke@skywalker.com").
		AssertJSONCount("assignable_roles", 4)

	fake.AssertSentCount(1)
	client.AssertDatabaseMissing("licenses", db.Values{"key": licenseKey})

	client.PostJSON("/api/licenses/activate", map[string]string{"key": licenseKey}).AssertForbidden()
}

func TestOnlyWhoManagesSettingsActivatesALicense(t *testing.T) {
	client, fake := newLicenseClient(t)

	client = tests.LogIn(client)

	client.PostJSON("/api/licenses/activate", nil).AssertUnprocessable().AssertInvalid("key")
	client.PostJSON("/api/licenses/activate", map[string]string{"key": licenseKey}).AssertForbidden()

	fake.AssertNothingSent()
}

type licenseWithoutActivation struct{ license.Stored }

func (licenseWithoutActivation) Activate(context.Context, string) (models.License, error) {
	return models.License{}, &web.Error{Status: http.StatusNotFound}
}

func TestAnAppThatDoesNotSellLicensesAnswersActivationWithNotFound(t *testing.T) {
	client, fake := newLicenseClient(t)
	services.From(client.Context()).License = licenseWithoutActivation{}
	boss := admin(client)

	client.ActingAs(&boss).PostJSON("/api/licenses/activate", map[string]string{"key": licenseKey}).AssertNotFound()

	fake.AssertNothingSent()
}

func TestALicenseThatCannotBeActivatedIsNotSaved(t *testing.T) {
	for name, test := range map[string]struct {
		answer  httpclienttest.Answer
		message string
	}{
		"from another store": {
			httpclienttest.JSON(licenseAnswer(1)), "This license key is not from Koel’s official store.",
		},
		"unknown to the service": {
			httpclienttest.JSON(map[string]string{"error": "license_key not found."}).WithStatus(http.StatusNotFound),
			"license_key not found.",
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			httpclienttest.New(client).Respond(activateURL, test.answer)

			_, err := license.Activate(client.Context(), licenseKey)

			if err == nil || err.Error() != test.message {
				t.Fatalf("unexpected error %v", err)
			}
			client.AssertDatabaseEmpty("licenses")
		})
	}
}

func TestTheLicenseStatusFollowsTheService(t *testing.T) {
	const day = 24 * time.Hour

	for name, test := range map[string]struct {
		answer httpclienttest.Answer
		after  time.Duration
		want   enums.LicenseStatus
	}{
		"valid":                     {httpclienttest.JSON(licenseAnswer(62685)), 0, enums.LicenseValid},
		"unknown key":               {httpclienttest.Status(http.StatusNotFound), day, enums.LicenseInvalid},
		"service broken":            {httpclienttest.Status(http.StatusBadGateway), 31 * day, enums.LicenseUnknown},
		"service broken soon after": {httpclienttest.Status(http.StatusBadGateway), 29 * day, enums.LicenseValid},
		"unreachable":               {httpclienttest.FailedConnection(), 31 * day, enums.LicenseUnknown},
		"unreadable":                {httpclienttest.Text("<html>"), 31 * day, enums.LicenseUnknown},
	} {
		t.Run(name, func(t *testing.T) {
			client, fake := newLicenseClient(t)
			fake.Respond(validateURL, test.answer)
			activateLicense(t, client)
			client.Travel(test.after)

			assertLicenseStatus(t, client, test.want)
		})
	}
}

func TestALicenseNeverValidatedIsUnknownWhenTheServiceIsBroken(t *testing.T) {
	client, fake := newLicenseClient(t)
	fake.Respond(validateURL, httpclienttest.Status(http.StatusBadGateway))
	activated := activateLicense(t, client)

	if err := model.Update(client.Context(), &activated, db.Values{"last_validated_at": nil}); err != nil {
		t.Fatal(err)
	}

	assertLicenseStatus(t, client, enums.LicenseUnknown)
}

func TestARejectedLicenseLosesTheGracePeriod(t *testing.T) {
	client, fake := newLicenseClient(t)
	fake.Respond(validateURL, httpclienttest.NewSequence(
		httpclienttest.Status(http.StatusNotFound),
		httpclienttest.Status(http.StatusBadGateway),
	))
	activateLicense(t, client)

	assertLicenseStatus(t, client, enums.LicenseInvalid)
	assertLicenseStatus(t, client, enums.LicenseUnknown)
}

func TestASettledStatusIsCachedAndAnUnknownOneAskedAgainSoon(t *testing.T) {
	client, fake := newLicenseClient(t)
	fake.Respond(validateURL, httpclienttest.NewSequence(
		httpclienttest.Status(http.StatusBadGateway),
		httpclienttest.JSON(licenseAnswer(62685)),
	))
	activateLicense(t, client)
	client.Travel(31 * 24 * time.Hour)
	assertLicenseStatus(t, client, enums.LicenseUnknown)

	isPlus := func() bool {
		plus, err := services.IsPlus(client.Context())
		if err != nil {
			t.Fatal(err)
		}

		return plus
	}

	client.Travel(14 * time.Minute)
	if isPlus() {
		t.Fatal("the status should still be unknown")
	}

	client.Travel(2 * time.Minute)
	if !isPlus() {
		t.Fatal("the service should be asked again")
	}

	client.Travel(6 * 24 * time.Hour)
	if !isPlus() {
		t.Fatal("the status should be cached")
	}
	fake.AssertSentCount(3)
}

func TestDeactivatingALicenseEndsKoelPlus(t *testing.T) {
	client, fake := newLicenseClient(t)
	fake.Respond(deactivateURL, httpclienttest.JSON(map[string]bool{"deactivated": true}))
	activateLicense(t, client)

	client.Command("koel:license:deactivate",
		laraveltest.Answer("Are you sure you want to deactivate your Koel Plus license?", "yes"),
	).AssertSuccessful()

	fake.AssertSent(func(request *httpclienttest.Request) bool {
		data := request.Data()

		return data["license_key"] == licenseKey && data["instance_id"] == licenseInstance
	})
	client.AssertDatabaseEmpty("licenses")
	if plus, err := services.IsPlus(client.Context()); plus || err != nil {
		t.Fatalf("Koel Plus should be off (%v)", err)
	}
}

func TestDeactivatingALicenseTheServiceDoesNotDeactivate(t *testing.T) {
	for name, test := range map[string]struct {
		answer    httpclienttest.Answer
		remaining int
	}{
		"unknown to it": {httpclienttest.Status(http.StatusNotFound), 0},
		"refused":       {httpclienttest.Status(http.StatusBadRequest), 1},
		"not done":      {httpclienttest.JSON(map[string]bool{"deactivated": false}), 1},
	} {
		t.Run(name, func(t *testing.T) {
			client, fake := newLicenseClient(t)
			fake.Respond(deactivateURL, test.answer)
			activated := activateLicense(t, client)

			err := license.Deactivate(client.Context(), activated)

			if failed := err != nil; failed != (test.remaining == 1) {
				t.Fatalf("unexpected error %v", err)
			}
			client.AssertDatabaseCount("licenses", test.remaining)
		})
	}
}

func TestTheStatusCommandShowsWhoTheLicenseBelongsTo(t *testing.T) {
	client, fake := newLicenseClient(t)
	fake.Respond(validateURL, httpclienttest.JSON(licenseAnswer(62685)))

	client.Command("koel:license:activate " + licenseKey).AssertSuccessful()

	client.Command("koel:license:status").
		AssertSuccessful().
		AssertOutputContains("License Key: ****-77b872934d51").
		AssertOutputContains("Registered To: Luke Skywalker <luke@skywalker.com>").
		AssertOutputMissing(licenseKey)
}

type licenseWithoutStoredKey struct{ license.Stored }

func (licenseWithoutStoredKey) Status(context.Context) (license.Status, error) {
	return license.Status{Kind: enums.LicenseValid}, nil
}

func TestTheStatusCommandFollowsTheAppsLicense(t *testing.T) {
	client, fake := newLicenseClient(t)
	services.From(client.Context()).License = licenseWithoutStoredKey{}

	client.Command("koel:license:status").
		AssertSuccessful().
		AssertErrorOutputContains("You have a valid Koel Plus license.").
		AssertOutputMissing("License Key")
	fake.AssertNothingSent()
}

func TestARefusedActivationFailsTheCommand(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond(activateURL, httpclienttest.FailedConnection())

	client.Command("koel:license:activate " + licenseKey).AssertFailed()
}
