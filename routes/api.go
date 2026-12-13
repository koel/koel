package routes

import (
	"net/http"

	"go.laravel.com/config"
	lmiddleware "go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/http/handlers/albums"
	"app/http/handlers/artistalbums"
	"app/http/handlers/onetimetokens"
	"app/http/handlers/othersessions"
	"app/http/handlers/passkeys"
	"app/http/handlers/passwordresets"
	"app/http/handlers/passwords"
	"app/http/handlers/sessions"
	"app/http/handlers/settings"
	"app/http/handlers/songdownloadurls"
	"app/http/handlers/songplayurls"
	"app/http/handlers/songs"
	"app/http/handlers/twofactor"
	"app/http/handlers/twofactorchallenges"
	"app/http/middleware"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Middleware(lmiddleware.ThrottlePerMinute(10).WithBucket("login")).Group(func(route *routing.Router) {
		route.Post("/me", sessions.Store)
		route.Post("/me/otp", onetimetokens.Store)
		route.Post("/me/two-factor-challenge", twofactorchallenges.Store)
		route.Get("/me/passkey-login-options", passkeys.LoginOptions)
		route.Post("/me/passkey-login", passkeys.Login)
		route.Delete("/me", sessions.Destroy)

		route.Middleware(middleware.DisabledInDemoForGuests(http.StatusForbidden)).Group(func(route *routing.Router) {
			route.Post("/forgot-password", passwordresets.Create)
			route.Post("/reset-password", passwordresets.Store)
		})
	})

	route.Middleware(middleware.APITokens).Group(func(route *routing.Router) {
		route.Get("/one-time-token", onetimetokens.Show)
		route.Get("/songs", songs.Index).Name("songs.index")
		route.Get("/songs/{song}/play-url", songplayurls.Show)
		route.Get("/songs/{song}/download-url", songdownloadurls.Show).Middleware(middleware.DownloadsAllowed)
		route.Get("/albums/{album}", albums.Show).Name("albums.show")
		route.Get("/artists/{artist}/albums", artistalbums.Index).Name("artists.albums.index")
		route.Put("/settings/media-path", settings.UpdateMediaPath)

		route.Delete("/me/two-factor", twofactor.Destroy)
		route.Get("/me/passkeys/confirmation-options", passkeys.ConfirmationOptions)
		route.Get("/me/passkeys", passkeys.Index)
		route.Delete("/me/passkeys/{passkey}", passkeys.Destroy)

		route.Middleware(middleware.DisabledInDemo(http.StatusForbidden)).Group(func(route *routing.Router) {
			route.Post("/me/passkeys/registration-options", passkeys.RegistrationOptions)
			route.Post("/me/passkeys", passkeys.Store)
			route.Delete("/me/sessions/others", othersessions.Destroy)
			route.Post("/me/two-factor", twofactor.Store)
			route.Post("/me/two-factor/confirm", twofactor.Confirm)
			route.Post("/me/two-factor/recovery-codes", twofactor.RegenerateRecoveryCodes)
		})

		route.Middleware(middleware.DisabledInDemo(http.StatusNoContent)).Group(func(route *routing.Router) {
			route.Put("/me/password", passwords.Update)
		})
	})
}
