// Package config reads Koel's settings from the same environment variables as PHP Koel and maps them onto the
// framework's configuration.
package config

import "go.laravel.com/config"

// Configure maps Koel's environment variables onto the framework's settings.
func Configure(cfg *config.Config, env *config.Env) {
	configureDatabase(&cfg.Database, env)
	configureCache(&cfg.Cache, env)
	configureFilesystems(&cfg.Filesystems, env)
	configureMail(&cfg.Mail, env)
	configureRedis(&cfg.Redis, env)
	configureSearch(&cfg.Search, env)
	configureBroadcasting(&cfg.Broadcasting)
	configureQueue(&cfg.Queue, env)
	configureLog(&cfg.Log, env)
	configureSocial(&cfg.Social, env)
}

func isSet(env *config.Env, name string) bool {
	_, ok := env.Lookup(name)

	return ok
}
