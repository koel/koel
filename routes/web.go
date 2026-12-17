package routes

import (
	"net/http"
	"time"

	"go.laravel.com/config"
	lmiddleware "go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/http/handlers/demosessions"
	"app/http/handlers/dropboxauthorizations"
	"app/http/handlers/embedstreams"
	"app/http/handlers/home"
	"app/http/handlers/itunessongs"
	"app/http/handlers/lastfmcallbacks"
	"app/http/handlers/manifests"
	"app/http/handlers/play"
	"app/http/handlers/playlistradiostreams"
	"app/http/handlers/radiostreams"
	"app/http/handlers/remote"
	"app/http/handlers/songdownloads"
	"app/http/handlers/sso"
	"app/http/middleware"
	"app/services/audiourls"
	"app/services/lastfm"
	"app/services/playlistradios"
)

// audioTimeout leaves Koel the time to fetch an episode, or to transcode a song, before the player gets it.
const audioTimeout = 10 * time.Minute

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show)
	route.Get("/remote", remote.Show)
	route.Get("/manifest.json", manifests.Show)
	route.Get("/manifest-remote.json", manifests.ShowRemote)
	route.Fallback(home.ShowDeepLink)

	route.Middleware(middleware.AudioTokens).
		Without(lmiddleware.EncryptCookies{}, lmiddleware.StartSession{}, lmiddleware.ValidateCSRFToken{}).
		Group(func(route *routing.Router) {
			route.Get("/play/{song}/{transcode?}/{bit_rate?}", play.Show).Timeout(audioTimeout)
			route.Get("/download/songs", songdownloads.Show).Middleware(middleware.DownloadsAllowed).Timeout(audioTimeout)
			route.Get("/radio/stream/{radio_station}", radiostreams.Show).Middleware(middleware.RadioEnabled)
		})

	route.Middleware(middleware.EmbeddingAllowed, lmiddleware.ValidateSignature{}, throttledEmbeds).
		Without(lmiddleware.EncryptCookies{}, lmiddleware.StartSession{}, lmiddleware.ValidateCSRFToken{}).
		Get("/embeds/{embed}/stream/{song}/{options}", embedstreams.Show).
		Name(audiourls.EmbedStreamRoute).
		Timeout(audioTimeout)

	route.Get("/demo/new-session", demosessions.Create).Middleware(lmiddleware.ThrottlePerMinute(10))

	// Go's router refuses "stream.mp3" in the pattern, as it can't tell which of the two radio routes is meant then.
	route.Get("/radio/{token}/{file}", playlistradiostreams.Show).
		Where("file", routing.In(playlistradios.StreamFile)).
		Name(playlistradios.StreamRoute).
		Middleware(lmiddleware.ThrottlePerMinute(60).WithBucket("playlist-radio")).
		Without(lmiddleware.EncryptCookies{}, lmiddleware.StartSession{}, lmiddleware.ValidateCSRFToken{})

	subsonicRoutes(route)

	// The framework builds its reset links with this name, though Koel mails its own.
	route.Get("/reset-password/{token}", home.ShowDeepLink).Name("password.reset")

	route.Get("/lastfm/callback", lastfmcallbacks.Show).Name(lastfm.CallbackRoute)

	route.Get("/itunes/song/{album}", itunessongs.Show).Middleware(middleware.AudioTokens, middleware.ITunesEnabled)

	route.Get("/auth/{provider}/redirect", sso.Redirect)
	route.Get("/auth/{provider}/callback", sso.Callback).Middleware(middleware.RequiresPlus(http.StatusNotFound))

	route.Get("/dropbox/authorize/{key}", dropboxauthorizations.Show).Middleware(middleware.RequiresPlus(http.StatusNotFound))
}
