package config

import (
	"net"
	"net/url"
	"strconv"

	"go.laravel.com/config"
)

func configureRedis(redis *config.Redis, env *config.Env) {
	if isSet(env, "REDIS_URL") {
		return
	}

	koelURL := koelRedisURL(env)
	for name, connection := range redis.Connections {
		connection.URL = koelURL
		redis.Connections[name] = connection
	}
}

func koelRedisURL(env *config.Env) string {
	redisURL := url.URL{
		Scheme: "redis",
		Host:   net.JoinHostPort(env.String("REDIS_HOST", "127.0.0.1"), strconv.Itoa(env.Int("REDIS_PORT", 6379))),
	}

	username := env.String("REDIS_USERNAME", "")
	if password, ok := env.Lookup("REDIS_PASSWORD"); ok {
		redisURL.User = url.UserPassword(username, password)
	} else if username != "" {
		redisURL.User = url.User(username)
	}

	return redisURL.String()
}
