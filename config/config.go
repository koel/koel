// Package config reads Koel's settings from the same environment variables as PHP Koel and maps them onto the
// framework's configuration.
package config

import "go.laravel.com/config"

// Configure maps Koel's environment variables onto the framework's settings.
func Configure(cfg *config.Config, env *config.Env) {
	configureName(cfg, env)
	configureDebugging(&cfg.App)
	configureSession(&cfg.Session, env)
	configureDatabase(&cfg.Database, env)
	configureCache(&cfg.Cache, env)
	configureFilesystems(&cfg.Filesystems, env)
	configureMail(&cfg.Mail, env)
	configureRedis(&cfg.Redis, env)
	configureSearch(&cfg.Search, env)
	configureBroadcasting(&cfg.Broadcasting)
	configureQueue(&cfg.Queue, env)
	configureLog(&cfg.Log, env)
	configureSocial(cfg, env)
}

func configureName(cfg *config.Config, env *config.Env) {
	if isSet(env, "APP_NAME") {
		return
	}

	cfg.App.Name = "Koel"
	if !isSet(env, "MAIL_FROM_NAME") {
		cfg.Mail.FromName = cfg.App.Name
	}
}

// configureDebugging keeps error details from visitors of PHP Koel's installations, whose .env turns debug mode on.
func configureDebugging(app *config.App) {
	app.Debug = app.Debug && app.Env == "local"
}

func configureSession(session *config.Session, env *config.Env) {
	if KoelFromEnv(env).ForcesHTTPS {
		session.Secure = config.SecureAlways
	}
}

func isSet(env *config.Env, name string) bool {
	_, ok := env.Lookup(name)

	return ok
}
