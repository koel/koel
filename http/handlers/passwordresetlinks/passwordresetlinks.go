package passwordresetlinks

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/services/login"
)

// Store answers the same whether the email has an account or not.
func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := login.SendResetPasswordLink(r, input.Email); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
