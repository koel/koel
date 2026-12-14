package config

import (
	"strings"

	"go.laravel.com/config"
)

func configureSocial(cfg *config.Config, env *config.Env) {
	sso := SSOFromEnv(env)
	if sso.GoogleClientID == "" || sso.GoogleClientSecret == "" {
		return
	}

	cfg.Social.Google = &config.OAuthClient{ClientID: sso.GoogleClientID, ClientSecret: sso.GoogleClientSecret}

	if koel := KoelFromEnv(env); koel.ForcesHTTPS {
		cfg.Social.Google.RedirectURI = strings.TrimRight(koel.SecureURL(cfg.App.URL), "/") + "/auth/google/callback"
	}
}
