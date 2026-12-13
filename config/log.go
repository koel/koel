package config

import "go.laravel.com/config"

func configureLog(log *config.Log, env *config.Env) {
	if isSet(env, "LOG_CHANNEL") {
		return
	}

	log.Channels = []config.LogChannel{{Name: "daily"}}
}
