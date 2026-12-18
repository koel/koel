package tests

import (
	"cmp"
	"context"
	"os"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/rate"

	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/services/license"
	"app/services/version"
)

// LatestVersion is the release GitHub has in tests, which never ask it.
const LatestVersion = "v999.0.0"

// New builds a test application on in-memory SQLite, or on the database TEST_DB_CONNECTION and TEST_DATABASE_URL
// name.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	options := bootstrap.Options(files())
	options.Env = config.NewEnv(map[string]string{
		"APP_KEY":               crypt.GenerateKey(crypt.AES256CBC),
		"APP_ENV":               "testing",
		"APP_DEBUG":             "true",
		"AWS_ACCESS_KEY_ID":     "testing",
		"AWS_SECRET_ACCESS_KEY": "testing",
		"BCRYPT_ROUNDS":         "4",
		"BROADCAST_CONNECTION":  "discard",
		"CACHE_STORE":           "memory",
		"DB_CONNECTION":         cmp.Or(os.Getenv("TEST_DB_CONNECTION"), "sqlite"),
		"DATABASE_URL":          cmp.Or(os.Getenv("TEST_DATABASE_URL"), "sqlite::memory:"),
		"FEATURE_STORE":         "memory",
		"INERTIA_SSR":           "false",
		"MAIL_MAILER":           "log",
		"OTEL_SDK_DISABLED":     "true",
		"QUEUE_CONNECTION":      "sync",
		"SEARCH_ENGINE":         "database",
		"SESSION_DRIVER":        "memory",
		"SMS_SENDER":            "log",
		"WORKFLOW_STORE":        "memory",
	})

	client := laraveltest.New(t, options, append([]laraveltest.Option{laraveltest.RefreshDatabase}, with...)...)

	services.From(client.Context()).MusicBrainzLimit = rate.PerSecond(1000)

	if err := cache.Put(client.Context(), version.LatestCacheKey, LatestVersion, time.Hour); err != nil {
		t.Fatal(err)
	}

	return client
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

type plusLicense struct{ license.Stored }

func (plusLicense) IsPlus(context.Context) (bool, error) {
	return true, nil
}

// Registering runs register after Koel's own registrations, as the app running Koel does to change Koel's lists.
func Registering(register func(app *laravel.Registrar)) laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		registerKoel := options.Register
		options.Register = func(app *laravel.Registrar) error {
			if err := registerKoel(app); err != nil {
				return err
			}

			register(app)

			return nil
		}
	})
}

// WithMailer sends mail through a mailer, not the log, which Koel's notices skip.
var WithMailer = laraveltest.Env(map[string]string{"MAIL_MAILER": "smtp"})

// WithLiveEvents stores the events for browsers, which tests leave out otherwise.
var WithLiveEvents = laraveltest.Env(map[string]string{"BROADCAST_CONNECTION": "sse"})

// EventsNamed are the live events sent to browsers, oldest first.
func EventsNamed(t testing.TB, client *laraveltest.Client, name string) []models.BroadcastEvent {
	t.Helper()

	events, err := model.Query[models.BroadcastEvent]().WhereEq("name", name).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return events
}

// Committing is a context whose changes other connections see, for tests of simultaneous transactions. Such a test
// deletes its records itself. SQLite keeps to the test's transaction, since its database is this client's alone.
func Committing(t testing.TB, client *laraveltest.Client) context.Context {
	t.Helper()

	ctx := client.Context()
	if db.From(ctx).Dialect() == db.SQLite {
		return ctx
	}

	database := config.From(ctx).Database
	connection, err := db.Open(db.Config{URL: database.Connections[database.Default].URL}, bootstrap.Options(files()).Drivers...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })

	encrypter, err := crypt.From(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return connection.WithEncrypter(encrypter).Context(ctx)
}
