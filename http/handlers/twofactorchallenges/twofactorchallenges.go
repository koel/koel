package twofactorchallenges

import (
	"net/http"

	"go.laravel.com/web"

	"app/http/requests"
	"app/services/login"
)

func Store(r *web.Request) *web.Response {
	challenge, err := r.Validate[requests.TwoFactorChallenge]()
	if err != nil {
		return web.Fail(err)
	}

	composite, err := login.LogInViaTwoFactorChallenge(r, challenge.LoginToken, challenge.Code)
	if err != nil {
		return web.Fail(err)
	}

	if composite == nil {
		return web.Abortf(http.StatusUnauthorized, "Invalid credentials")
	}

	return web.JSON(composite)
}
