package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	koelconfig "app/config"
	"app/console"
	"app/database/migrations"
	"app/database/schema"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/services/broadcasting"
	"app/services/mailers"
	"app/services/searchindex"
)

var ticks = []laravel.Tick{
	searchindex.BuildMissingIndexes(),
	broadcasting.DeliverEvents(),
	broadcasting.PruneEvents(),
}

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},

		Views:  resources.Views,
		Errors: web.Errors{Render: renderError},

		Configure: koelconfig.Configure,
		Services:  laravel.BuildServices(services.New),
		Register:  register,

		Drivers:    []db.Driver{sqlite.Driver, koelconfig.MySQLDriver, postgres.Driver},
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
	})

	return nil
}
