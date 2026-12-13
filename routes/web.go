package routes

import (
	"net/http"

	"go.laravel.com/config"
	lmiddleware "go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/http/handlers/lastfmcallbacks"
	"app/http/handlers/passwordresets"
	"app/http/handlers/play"
	"app/http/handlers/songdownloads"
	"app/http/handlers/sso"
	"app/http/middleware"
	"app/services/lastfm"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(middleware.AudioTokens).
		Without(lmiddleware.EncryptCookies{}, lmiddleware.StartSession{}, lmiddleware.ValidateCSRFToken{}).
		Group(func(route *routing.Router) {
			route.Get("/play/{song}/{transcode?}/{bit_rate?}", play.Show)
			route.Get("/download/songs", songdownloads.Show).Middleware(middleware.DownloadsAllowed)
		})

	route.Get("/reset-password/{token}", passwordresets.Show).Name("password.reset")

	route.Get("/lastfm/callback", lastfmcallbacks.Show).Name(lastfm.CallbackRoute)

	route.Get("/auth/{provider}/redirect", sso.Redirect)
	route.Get("/auth/{provider}/callback", sso.Callback).Middleware(middleware.RequiresPlus(http.StatusNotFound))
}
