package sso

import (
	"net/http"
	"net/url"

	"go.laravel.com/auth/social"
	"go.laravel.com/web"

	"app/services"
	"app/services/login"
	"app/services/sso"
)

var providerLabels = map[string]string{
	string(social.Google):     sso.Google,
	sso.OpenIDConnectProvider: sso.OpenIDConnect,
}

// Redirect offers only accounts of the hosted domain on Google.
func Redirect(r *web.Request) *web.Response {
	provider, failure := providerOf(r)
	if failure != nil {
		return failure
	}

	if provider == social.Google {
		return social.RedirectWith(r, provider, social.Options{
			Params: url.Values{"hd": {services.From(r).SSO.GoogleHostedDomain}},
		})
	}

	authorizationURL, err := sso.OpenIDConnectAuthorizationURL(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(authorizationURL)
}

// Callback hands the outcome to the window that opened the login popup.
func Callback(r *web.Request) *web.Response {
	provider, failure := providerOf(r)
	if failure != nil {
		return failure
	}

	profile, err := profileOf(r, provider)
	if err != nil {
		return web.Fail(err)
	}

	config := services.From(r).SSO
	if provider == social.Google && profile.Raw["hd"] != config.GoogleHostedDomain {
		return web.Abort(http.StatusForbidden)
	}

	ssoUser := sso.UserOfProfile(*profile, providerLabels[string(provider)])
	if ssoUser == nil {
		return web.Abortf(http.StatusForbidden, "The provider hasn't verified your email address.")
	}

	user, err := sso.CreateOrUpdateUser(r, *ssoUser, config.DefaultRole())
	if err != nil {
		return web.Fail(err)
	}

	outcome, err := login.LogInOrStartTwoFactorChallenge(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("sso-callback", map[string]any{"LoginResponse": outcome})
}

func providerOf(r *web.Request) (social.Provider, *web.Response) {
	name := r.PathValue("provider")
	if _, known := providerLabels[name]; !known {
		return "", web.Abort(http.StatusNotFound)
	}

	return social.Provider(name), nil
}

func profileOf(r *web.Request, provider social.Provider) (*social.Profile, error) {
	if provider == sso.OpenIDConnectProvider {
		return sso.OpenIDConnectProfile(r)
	}

	return social.User(r, provider)
}
