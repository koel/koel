package tests

import (
	"cmp"
	"os"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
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
