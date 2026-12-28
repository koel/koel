// Package services builds the application's shared services and settings.
package services

import (
	"context"
	"io/fs"
	"net/http"
	"sync/atomic"

	"github.com/coreos/go-oidc/v3/oidc"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	koelconfig "app/config"
	"app/models"
	"app/services/errortracking"
	"app/services/eventstreams"
	"app/services/frontend"
	"app/services/license"
	"app/services/onair"
	"app/services/remotedisk"
	"app/services/safehttp"
	"app/services/terminal"
	"app/support"
	"app/values"
)

type Services struct {
	Koel      koelconfig.Koel
	Streaming koelconfig.Streaming
	SSO       koelconfig.SSO
	Search    koelconfig.Search
	Mail      koelconfig.Mail
	Passkeys  koelconfig.Passkeys
	Dropbox   koelconfig.Dropbox
	SFTP      koelconfig.SFTP
	WebDAV    koelconfig.WebDAV
	License   license.Service
	Frontend  *frontend.Frontend

	// Errors are sent to Sentry if the administrator has set it up.
	Errors *errortracking.Tracker

	// ExampleEnv is the .env that a new installation starts with.
	ExampleEnv []byte

	// OutdatedSettings say what to change in a .env that PHP Koel wrote.
	OutdatedSettings []string

	// CustomPreferences are kept and shown next to Koel's own user preferences.
	CustomPreferences values.CustomPreferences

	// CheckLogin returns an error to refuse a user tokens or a two-factor challenge, and may run twice in one login. Nil
	// refuses no one. Subsonic clients and existing tokens don't pass through it, but through UserMiddleware.
	CheckLogin func(ctx context.Context, user models.User) error

	// HomeURL is the address that links in mails to the user start with.
	HomeURL func(ctx context.Context, user models.User) string

	// VisitedOrganization is the one whose brand a visitor sees, and that a new user of a single sign-on provider joins.
	// Nil stands for users.DefaultOrganization.
	VisitedOrganization func(ctx context.Context) (models.Organization, error)

	// UserMiddleware runs once an API token, an audio link or token, or Subsonic credentials have named the user, before
	// the route's own middleware. Public embeds and radio links have no logged-in user, so they skip it.
	UserMiddleware web.Stack

	// ActingForSomeoneElse is whether the request comes from someone the app running Koel lets act as the user. Koel
	// then refuses the routes that change the account's sign-in, its connected services and other users. Nil acts for
	// no one.
	ActingForSomeoneElse func(r *web.Request) bool

	// UserRules decide who manages which user and the settings. Nil stands for users.KoelRules.
	UserRules UserRules

	// RunAgain repeats the running command in a new process without these environment variables.
	RunAgain func(ctx context.Context, withoutVariables []string) error

	// Disks are the places off this server where song files can be.
	Disks remotedisk.Disks

	// DiskTransport carries the requests to Dropbox and WebDAV servers.
	DiskTransport http.RoundTripper

	// UploadSigner lets browsers send files straight to S3.
	UploadSigner remotedisk.UploadSigner

	// SafeHTTP is for the addresses that users type in, and the ones that feeds and stations lead to.
	SafeHTTP *httpclient.Client

	// MusicBrainzLimit is the rate MusicBrainz allows an IP address, shared by every process of the installation.
	MusicBrainzLimit rate.Limit

	// RadioBroadcasts are the playlist radios that someone listens to.
	RadioBroadcasts *onair.Broadcasts

	// SendsLiveEvents is whether browsers hear of changes as they happen.
	SendsLiveEvents bool

	// EventStreams are the browsers connected to this server for live events.
	EventStreams *eventstreams.Hub

	OpenIDConnectProvider atomic.Pointer[oidc.Provider]
}

// New takes the files that are compiled into the binary.
func New(env *config.Env, app *laravel.App, files Files) Services {
	dropbox, sftp, webdav := koelconfig.DropboxFromEnv(env), koelconfig.SFTPFromEnv(env), koelconfig.WebDAVFromEnv(env)

	return Services{
		Koel:            koelconfig.KoelFromEnv(env),
		Streaming:       koelconfig.StreamingFromEnv(env),
		SSO:             koelconfig.SSOFromEnv(env),
		SendsLiveEvents: koelconfig.SendsLiveEvents(env),
		Search:          koelconfig.SearchFromEnv(env),
		Mail:            koelconfig.MailFromEnv(env),
		Passkeys:        koelconfig.PasskeysFromEnv(env),
		Errors:          errortracking.New(koelconfig.SentryFromEnv(env).DSN, string(app.Config().App.Env), nil),
		Dropbox:         dropbox,
		SFTP:            sftp,
		WebDAV:          webdav,
		Disks:           remotedisk.NewDisks(dropbox, sftp, webdav, http.DefaultTransport),
		DiskTransport:   http.DefaultTransport,
		UploadSigner:    remotedisk.NewUploadSigner(koelconfig.S3FromEnv(env)),
		License:         license.Stored{},
		HomeURL:         appURL,
		Frontend:        frontend.New(files.Public),
		ExampleEnv:      files.ExampleEnv,
		RunAgain:        terminal.RunAgain,
		SafeHTTP:        safehttp.NewClient(),
		RadioBroadcasts: onair.NewBroadcasts(),
		EventStreams:    eventstreams.NewHub(),

		MusicBrainzLimit: rate.PerSecond(1),
		OutdatedSettings: koelconfig.OutdatedSettings(env),
	}
}

// Files are the ones compiled into the binary.
type Files struct {
	Public     fs.FS
	ExampleEnv []byte
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// OriginOf is the scheme and host that links in the response start with, such as https://music.example.com.
func OriginOf(r *web.Request) string {
	return From(r).Koel.SecureURL(r.Root())
}

// ClientURL is the address of a page of the web app, for a mail to the user.
func ClientURL(ctx context.Context, user models.User, path string) string {
	return From(ctx).Koel.ClientURL(From(ctx).HomeURL(ctx, user), path)
}

// ClientLink is the entry named client-url that starts each list of mail links: it makes the path of a page of the
// web app into its address.
func ClientLink(ctx context.Context, path string, user models.User) (string, error) {
	return ClientURL(ctx, user, path), nil
}

// MailLink is the link in a mail to the user: the path of a page of the web app, passed through the list of Link in
// order.
func MailLink[Link ~func(ctx context.Context, link string, user models.User) (string, error)](
	ctx context.Context, path string, user models.User,
) (string, error) {
	link := path
	for _, entry := range *laravel.ServicesOf[*support.NamedList[Link]](ctx) {
		var err error
		if link, err = entry.Value(ctx, link, user); err != nil {
			return "", err
		}
	}

	return link, nil
}

func appURL(ctx context.Context, _ models.User) string {
	return config.From(ctx).App.URL
}

func IsPlus(ctx context.Context) (bool, error) {
	return From(ctx).License.IsPlus(ctx)
}
