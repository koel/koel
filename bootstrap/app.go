package bootstrap

import (
	"context"
	"html/template"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	koelconfig "app/config"
	"app/console"
	"app/database/migrations"
	"app/database/schema"
	koelmiddleware "app/http/middleware"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/services/broadcasting"
	"app/services/listeningsessions"
	"app/services/mailers"
	"app/services/searchindex"
)

var ticks = []laravel.Tick{
	searchindex.BuildMissingIndexes(),
	broadcasting.DeliverEvents(),
	broadcasting.PruneEvents(),
	listeningsessions.TrackPresence(),
}

func Options(files services.Files) laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},

		Views:  resources.Views,
		Errors: web.Errors{Render: renderError, Report: reportError},
		ViewFuncs: func(ctx context.Context) template.FuncMap {
			return template.FuncMap{"vite": func(entries ...string) (template.HTML, error) {
				return services.From(ctx).Frontend.Tags(ctx, entries...)
			}}
		},

		Configure:  koelconfig.Configure,
		LogHandler: warnOfInvalidSentryDSN,
		Services: laravel.BuildServices(func(env *config.Env, app *laravel.App) services.Services {
			return services.New(env, app, files)
		}),
		Register: register,

		Drivers:    []db.Driver{koelconfig.SQLiteDriver, koelconfig.MySQLDriver, postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Morphs:     models.All,

		Searchable: models.Searchable,
		Ticks:      ticks,

		Commands:  console.All,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Schedule:  console.Schedule,
	}
}

func register(app *laravel.Registrar) error {
	mail := koelconfig.MailFromEnv(app.Env())
	app.Mailer(koelconfig.SMTP, mailers.NewSMTP(mail.SMTP))
	app.Mailer(koelconfig.Sendmail, mailers.NewSendmail(mail.Sendmail))

	settings := koelconfig.SearchFromEnv(app.Env())
	app.SearchEngine(koelconfig.Bleve, searchindex.NewBleveFromConfig(app.Config().App, settings))
	app.SearchEngine(koelconfig.Algolia, searchindex.NewAlgolia(settings))

	koel := koelconfig.KoelFromEnv(app.Env())
	app.Middleware(func(m *laravel.Middleware) {
		m.Proxies = koel.TrustedProxies

		if hosts := koel.TrustedHosts; len(hosts) > 0 {
			m.Replace(middleware.TrustHosts{Hosts: hosts})
		} else {
			m.Remove(middleware.TrustHosts{})
		}

		m.Global.Prepend(koelmiddleware.FramedEmbeds)
		m.Global.Append(koelmiddleware.FrontendFiles)
		m.Global.Append(koelmiddleware.CachedImages)
		m.API.Prepend(koelmiddleware.BuildHeader)
		m.API.Append(koelmiddleware.CompressedAnswers)
	})

	return nil
}
