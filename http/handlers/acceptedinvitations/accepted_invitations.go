package acceptedinvitations

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/services/invitations"
	"app/services/login"
)

// Store logs the new user in.
func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.AcceptInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := invitations.Accept(r, input.Token, input.Name, input.Password)
	if err != nil {
		return web.Fail(err)
	}

	composite, err := login.LogIn(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(composite)
}
