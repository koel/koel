package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/http/handlers/passwordresets"
	"app/http/handlers/sso"
	"app/http/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/reset-password/{token}", passwordresets.Show).Name("password.reset")

	route.Get("/auth/{provider}/redirect", sso.Redirect)
	route.Get("/auth/{provider}/callback", sso.Callback).Middleware(middleware.RequiresPlus(http.StatusNotFound))
}
