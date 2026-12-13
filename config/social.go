package config

import "go.laravel.com/config"

func configureSocial(social *config.Social, env *config.Env) {
	sso := SSOFromEnv(env)
	if sso.GoogleClientID == "" || sso.GoogleClientSecret == "" {
		return
	}

	social.Google = &config.OAuthClient{ClientID: sso.GoogleClientID, ClientSecret: sso.GoogleClientSecret}
}
