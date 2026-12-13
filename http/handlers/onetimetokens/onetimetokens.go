package onetimetokens

import (
	"net/http"

	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/services/login"
)

// Show gives a token for logging in on another device, such as by QR code.
func Show(r *web.Request) *web.Response {
	token, err := login.IssueOneTimeToken(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"token": token})
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.OneTimeTokenLogin]()
	if err != nil {
		return web.Fail(err)
	}

	token := ""
	if input.Token != nil {
		token = *input.Token
	}

	composite, err := login.LogInViaOneTimeToken(r, token)
	if err != nil {
		return web.Fail(err)
	}

	if composite == nil {
		return web.Abortf(http.StatusUnauthorized, "Invalid credentials")
	}

	return web.JSON(composite)
}
