package sessions

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/services/login"
	"app/services/tokens"
)

func Store(r *web.Request) *web.Response {
	credentials, err := r.Validate[requests.Credentials]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, credentials.Email, credentials.Password)
	if err != nil {
		return web.Fail(err)
	}

	if user == nil {
		return web.Abortf(http.StatusUnauthorized, "Invalid credentials")
	}

	outcome, err := login.LogInOrStartTwoFactorChallenge(r, *user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(outcome)
}

// Destroy always succeeds, even with a token that's already gone.
func Destroy(r *web.Request) *web.Response {
	if token := r.BearerToken(); token != "" {
		if err := tokens.DeleteComposite(r, token); err != nil {
			r.Report(err)
		}
	}

	return web.NoContent()
}
