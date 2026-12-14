package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestEachVisitorOfTheDemoGetsAnAccountForTheirAddress(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"KOEL_DEMO": "true"})).WithoutRedirects()

	for _, ip := range []string{"192.0.2.1", "192.0.2.2", "192.0.2.1"} {
		client.WithIP(ip).WithHeader("User-Agent", "Mozilla/5.0 (Macintosh) Firefox/145.0").
			Get("/demo/new-session").AssertRedirect("/")
	}
	client.WithIP("192.0.2.3").WithHeader("User-Agent", "Googlebot/2.1").
		Get("/demo/new-session").
		AssertSessionHas("demo_account", map[string]any{"email": "demo@koel.dev", "password": "demo"})

	emails, err := model.Query[models.User]().OrderBy("email").Pluck[string](client.Context(), "email")
	if err != nil {
		t.Fatal(err)
	}

	visitors := 0
	for _, email := range emails {
		if strings.HasSuffix(email, "@demo.koel.dev") {
			visitors++
		}
	}
	if visitors != 2 || len(emails) != 3 {
		t.Errorf("the visitors got the accounts %v", emails)
	}
}

func TestDemoAccountsAreOnlyForTheDemo(t *testing.T) {
	client := tests.New(t)

	client.Get("/demo/new-session").AssertForbidden()
	client.GetJSON("/api/demo/credits").AssertOK().AssertExactJSON([]any{})
}

func TestTheServerAnswersAPing(t *testing.T) {
	tests.New(t).Get("/api/ping").AssertOK()
}
