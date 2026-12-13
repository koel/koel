// Package services builds the application's shared services and settings.
package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	koelconfig "app/config"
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
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
