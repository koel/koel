// Package services builds the application's shared services and settings.
package services

import (
	"context"
	"sync/atomic"

	"github.com/coreos/go-oidc/v3/oidc"
	laravel "go.laravel.com"
	"go.laravel.com/config"

	koelconfig "app/config"
	"app/services/license"
	"app/services/terminal"
	"app/values"
)

type Services struct {
	Koel            koelconfig.Koel
	Streaming       koelconfig.Streaming
	SSO             koelconfig.SSO
	BroadcastClient koelconfig.BroadcastClient
	Search          koelconfig.Search
	Mail            koelconfig.Mail
	Passkeys        koelconfig.Passkeys
	Sentry          koelconfig.Sentry
	Dropbox         koelconfig.Dropbox
	SFTP            koelconfig.SFTP
	WebDAV          koelconfig.WebDAV
	License         license.Service

	// CustomPreferences are kept and shown next to Koel's own user preferences.
	CustomPreferences values.CustomPreferences

	// RunAgain repeats the running command in a new process without these environment variables.
	RunAgain func(ctx context.Context, withoutVariables []string) error

	OpenIDConnectProvider atomic.Pointer[oidc.Provider]
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Koel:            koelconfig.KoelFromEnv(env),
		Streaming:       koelconfig.StreamingFromEnv(env),
		SSO:             koelconfig.SSOFromEnv(env),
		BroadcastClient: koelconfig.BroadcastClientFromEnv(env),
		Search:          koelconfig.SearchFromEnv(env),
		Mail:            koelconfig.MailFromEnv(env),
		Passkeys:        koelconfig.PasskeysFromEnv(env),
		Sentry:          koelconfig.SentryFromEnv(env),
		Dropbox:         koelconfig.DropboxFromEnv(env),
		SFTP:            koelconfig.SFTPFromEnv(env),
		WebDAV:          koelconfig.WebDAVFromEnv(env),
		License:         license.Stored{},
		RunAgain:        terminal.RunAgain,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func IsPlus(ctx context.Context) (bool, error) {
	return From(ctx).License.IsPlus(ctx)
}
