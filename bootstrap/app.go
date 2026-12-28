package bootstrap

import (
	"context"
	"html/template"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/middleware"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	koelconfig "app/config"
	"app/console"
	"app/database/migrations"
	"app/database/schema"
	"app/http/handlers/initialdata"
	koelmiddleware "app/http/middleware"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/services/broadcasting"
	"app/services/emailchange"
	"app/services/invitations"
	"app/services/listeningsessions"
	"app/services/login"
	"app/services/mailers"
	"app/services/pages"
	"app/services/searchindex"
	"app/services/statistics"
	"app/services/uploads"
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

		Views:    resources.Views,
		Errors:   web.Errors{Render: renderError, Report: reportError},
		Password: rule.Password.Min(10).Letters().Numbers().Symbols(),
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
		Listeners: listeners.All().Values(),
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

	app.Services(new(initialdata.Steps()))
	app.Services(new(resources.CurrentUserSteps()))
	app.Services(new(statistics.LibraryFigures()))
	app.Services(new(pages.ShellSteps()))
	app.Services(new(invitations.Links()))
	app.Services(new(login.PasswordResetLinks()))
	app.Services(new(emailchange.Links()))
	app.Services(new(uploads.JobQueueChoices()))

	koel := koelconfig.KoelFromEnv(app.Env())
	app.Middleware(func(m *laravel.Middleware) {
		m.TrustedProxies = koel.TrustedProxies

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

	return koelconfig.PHPOnlySettings(app.Env())
}
