package passwordresets

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/services/login"
)

// Create answers the same whether the email has an account or not.
func Create(r *web.Request) *web.Response {
	input, err := r.Validate[requests.ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := login.SendResetPasswordLink(r, input.Email); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.ResetPassword]()
	if err != nil {
		return web.Fail(err)
	}

	reset, err := login.ResetPassword(r, input.Email, input.Password, input.Token)
	if err != nil {
		return web.Fail(err)
	}

	if !reset {
		return web.Invalid("token", "Invalid or expired token.")
	}

	return web.NoContent()
}
