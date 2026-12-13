package config

import "go.laravel.com/config"

func configureCache(cache *config.Cache, env *config.Env) {
	if isSet(env, "CACHE_STORE") {
		return
	}

	cache.Store = storeForKoelDriver(env.String("CACHE_DRIVER", "file"))
}

func storeForKoelDriver(driver string) string {
	switch driver {
	case "redis":
		return "redis"
	case "array":
		return "memory"
	default:
		return "database"
	}
}
