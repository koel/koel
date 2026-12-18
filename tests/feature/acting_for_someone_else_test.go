package feature_test

import (
	"testing"

	"go.laravel.com/web"

	"app/database/factories"
	"app/services"
	"app/tests"
)

func actingForSomeoneElse(acting bool) func(*web.Request) bool {
	return func(*web.Request) bool { return acting }
}

func TestAccountRoutesRefuseWhoeverActsForTheUser(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).ActingForSomeoneElse = actingForSomeoneElse(true)
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	client.PostJSON("/api/me/two-factor/confirm", map[string]string{"code": "123456"}).AssertForbidden()
	client.GetJSON("/api/me").AssertOK()
}

func TestAccountRoutesLetTheUserInPerson(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).ActingForSomeoneElse = actingForSomeoneElse(false)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/api/me/two-factor", nil).AssertOK()
}
