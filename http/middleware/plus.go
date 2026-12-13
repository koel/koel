package middleware

import (
	"go.laravel.com/web"

	"app/services"
)

// RequiresPlus answers with the status outside Koel Plus.
func RequiresPlus(status int) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		plus, err := services.IsPlus(r)
		if err != nil {
			return web.Fail(err)
		}

		if !plus {
			return web.Abort(status)
		}

		return next(r)
	})
}
