package tests

import (
	"cmp"
	"context"
	"os"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/database/factories"
	"app/services"
)

// New builds a test application on in-memory SQLite, or on the database TEST_DB_CONNECTION and TEST_DATABASE_URL
// name.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":           "testing",
			"APP_DEBUG":         "true",
			"DB_CONNECTION":     cmp.Or(os.Getenv("TEST_DB_CONNECTION"), "sqlite"),
			"DATABASE_URL":      cmp.Or(os.Getenv("TEST_DATABASE_URL"), "sqlite::memory:"),
			"OTEL_SDK_DISABLED": "true",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// LogIn sends the client's requests as a new user.
func LogIn(client *laraveltest.Client) *laraveltest.Client {
	user := client.Create(factories.User)

	return client.ActingAs(&user)
}

// Plus runs the client's application as Koel Plus.
func Plus(client *laraveltest.Client) *laraveltest.Client {
	services.From(client.Context()).License = plusLicense{}

	return client
}

type plusLicense struct{}

func (plusLicense) IsPlus(context.Context) (bool, error) {
	return true, nil
}

// WithMailer sends mail through a mailer, not the log, which Koel's notices skip.
var WithMailer = laraveltest.Env(map[string]string{"MAIL_MAILER": "smtp"})
