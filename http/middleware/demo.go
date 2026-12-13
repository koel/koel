package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
)

// DisabledInDemo keeps everyone but admins from the routes in demo mode. With http.StatusNoContent, it pretends
// the action worked.
func DisabledInDemo(status int) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		if !services.From(r).Koel.IsDemo {
			return next(r)
		}

		role, err := repositories.GetUserRole(r, *r.User[models.User]())
		if err != nil {
			return web.Fail(err)
		}

		if role == enums.RoleAdmin {
			return next(r)
		}

		return refuseInDemo(status)
	})
}

// DisabledInDemoForGuests is DisabledInDemo for routes nobody is logged in to.
func DisabledInDemoForGuests(status int) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		if services.From(r).Koel.IsDemo {
			return refuseInDemo(status)
		}

		return next(r)
	})
}

func refuseInDemo(status int) *web.Response {
	if status == http.StatusNoContent {
		return web.NoContent()
	}

	return web.Abortf(status, "This action is disabled in demo mode.")
}
