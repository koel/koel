// Package services builds the application's shared services and settings.
package services

import (
	"context"
	"sync/atomic"

	"github.com/coreos/go-oidc/v3/oidc"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
	"go.laravel.com/rate"

	koelconfig "app/config"
	"app/services/eventstreams"
	"app/services/license"
	"app/services/onair"
	"app/services/safehttp"
	"app/services/terminal"
	"app/values"
)

type Services struct {
	Koel      koelconfig.Koel
	Streaming koelconfig.Streaming
	SSO       koelconfig.SSO
	Search    koelconfig.Search
	Mail      koelconfig.Mail
	Passkeys  koelconfig.Passkeys
	Sentry    koelconfig.Sentry
	Dropbox   koelconfig.Dropbox
	SFTP      koelconfig.SFTP
	WebDAV    koelconfig.WebDAV
	License   license.Service

	// CustomPreferences are kept and shown next to Koel's own user preferences.
	CustomPreferences values.CustomPreferences

	// RunAgain repeats the running command in a new process without these environment variables.
	RunAgain func(ctx context.Context, withoutVariables []string) error

	// SafeHTTP is for the addresses that users type in, and the ones that feeds and stations lead to.
	SafeHTTP *httpclient.Client

	// MusicBrainzLimit is the rate MusicBrainz allows an IP address, shared by every process of the installation.
	MusicBrainzLimit rate.Limit

	// RadiosOnAir are the playlist radios that someone listens to.
	RadiosOnAir *onair.Stations

	// SendsLiveEvents is whether browsers hear of changes as they happen.
	SendsLiveEvents bool

	// EventStreams are the browsers connected to this server for live events.
	EventStreams *eventstreams.Hub

	OpenIDConnectProvider atomic.Pointer[oidc.Provider]
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Koel:            koelconfig.KoelFromEnv(env),
		Streaming:       koelconfig.StreamingFromEnv(env),
		SSO:             koelconfig.SSOFromEnv(env),
		SendsLiveEvents: koelconfig.SendsLiveEvents(env),
		Search:          koelconfig.SearchFromEnv(env),
		Mail:            koelconfig.MailFromEnv(env),
		Passkeys:        koelconfig.PasskeysFromEnv(env),
		Sentry:          koelconfig.SentryFromEnv(env),
		Dropbox:         koelconfig.DropboxFromEnv(env),
		SFTP:            koelconfig.SFTPFromEnv(env),
		WebDAV:          koelconfig.WebDAVFromEnv(env),
		License:         license.Stored{},
		RunAgain:        terminal.RunAgain,
		SafeHTTP:        safehttp.NewClient(),
		RadiosOnAir:     onair.NewStations(),
		EventStreams:    eventstreams.NewHub(),

		MusicBrainzLimit: rate.PerSecond(1),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func IsPlus(ctx context.Context) (bool, error) {
	return From(ctx).License.IsPlus(ctx)
}
