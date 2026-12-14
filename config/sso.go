package config

import (
	"strings"

	"go.laravel.com/config"

	"app/enums"
)

type SSO struct {
	GoogleClientID               string
	GoogleClientSecret           string
	GoogleHostedDomain           string
	OIDCIssuer                   string
	OIDCClientID                 string
	OIDCClientSecret             string
	OIDCButtonLabel              string
	DefaultRoleName              string
	ProxyAuthEnabled             bool
	ProxyAuthUserHeader          string
	ProxyAuthPreferredNameHeader string
	ProxyAuthAllowedAddresses    []string
}

func SSOFromEnv(env *config.Env) SSO {
	return SSO{
		GoogleClientID:               env.String("SSO_GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:           env.String("SSO_GOOGLE_CLIENT_SECRET", ""),
		GoogleHostedDomain:           env.String("SSO_GOOGLE_HOSTED_DOMAIN", ""),
		OIDCIssuer:                   env.String("SSO_OIDC_ISSUER", ""),
		OIDCClientID:                 env.String("SSO_OIDC_CLIENT_ID", ""),
		OIDCClientSecret:             env.String("SSO_OIDC_CLIENT_SECRET", ""),
		OIDCButtonLabel:              env.String("SSO_OIDC_BUTTON_LABEL", "OpenID Connect"),
		DefaultRoleName:              env.String("SSO_DEFAULT_ROLE", ""),
		ProxyAuthEnabled:             env.Bool("PROXY_AUTH_ENABLED", false),
		ProxyAuthUserHeader:          env.String("PROXY_AUTH_USER_HEADER", "remote-user"),
		ProxyAuthPreferredNameHeader: env.String("PROXY_AUTH_PREFERRED_NAME_HEADER", "remote-preferred-name"),
		ProxyAuthAllowedAddresses:    env.List("PROXY_AUTH_ALLOW_LIST"),
	}
}

func (sso SSO) DefaultRole() enums.Role {
	role, err := enums.ParseRole(strings.ToLower(sso.DefaultRoleName))
	if err != nil {
		return enums.RoleUser
	}

	return role
}

func (sso SSO) Providers() []string {
	var providers []string
	if sso.GoogleClientID != "" && sso.GoogleClientSecret != "" && sso.GoogleHostedDomain != "" {
		providers = append(providers, "Google")
	}

	if sso.HasOpenIDConnect() {
		providers = append(providers, "OpenID Connect")
	}

	return providers
}

func (sso SSO) HasOpenIDConnect() bool {
	return sso.OIDCIssuer != "" && sso.OIDCClientID != "" && sso.OIDCClientSecret != ""
}

type Passkeys struct {
	UserHandleSecret string

	// Domain is the one that passkeys belong to, or empty for the host of APP_URL.
	Domain string
}

func PasskeysFromEnv(env *config.Env) Passkeys {
	return Passkeys{
		UserHandleSecret: env.String("PASSKEYS_USER_HANDLE_SECRET", ""),
		Domain:           strings.ToLower(env.String("PASSKEYS_DOMAIN", "")),
	}
}

type Sentry struct {
	DSN string
}

func SentryFromEnv(env *config.Env) Sentry {
	return Sentry{DSN: env.String("SENTRY_LARAVEL_DSN", "")}
}
