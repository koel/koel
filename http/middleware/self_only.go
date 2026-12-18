package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/services"
)

// SelfOnly keeps the routes to the user in person, refusing whoever the app running Koel lets act as them.
var SelfOnly web.MiddlewareFunc = func(r *web.Request, next web.Next) *web.Response {
	if actingForSomeoneElse := services.From(r).ActingForSomeoneElse; actingForSomeoneElse != nil && actingForSomeoneElse(r) {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
