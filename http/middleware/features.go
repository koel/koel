package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/config"
	"app/services"
)

var (
	// DownloadsAllowed hides the routes when ALLOW_DOWNLOAD is off.
	DownloadsAllowed = hiddenUnless(func(koel config.Koel) bool { return koel.AllowsDownload })

	// RadioEnabled hides the routes when RADIO_ENABLED is off.
	RadioEnabled = hiddenUnless(func(koel config.Koel) bool { return koel.UsesRadio })

	// PodcastsEnabled hides the routes when PODCASTS_ENABLED is off.
	PodcastsEnabled = hiddenUnless(func(koel config.Koel) bool { return koel.UsesPodcasts })

	// AIEnabled hides the routes when AI_ENABLED is off.
	AIEnabled = hiddenUnless(func(koel config.Koel) bool { return koel.UsesAI })

	// MediaBrowserEnabled hides the routes when MEDIA_BROWSER_ENABLED is off.
	MediaBrowserEnabled = hiddenUnless(func(koel config.Koel) bool { return koel.MediaBrowserEnabled })

	// TicketmasterEnabled hides the routes when TICKETMASTER_API_KEY is empty.
	TicketmasterEnabled = hiddenUnless(func(koel config.Koel) bool { return koel.TicketmasterAPIKey != "" })

	// EmbeddingAllowed hides the routes when EMBED_ENABLED is off.
	EmbeddingAllowed = hiddenUnless(func(koel config.Koel) bool { return koel.AllowsEmbedding })

	// ITunesEnabled hides the routes when USE_ITUNES is off.
	ITunesEnabled = hiddenUnless(func(koel config.Koel) bool { return koel.UsesITunes })
)

func hiddenUnless(isOn func(config.Koel) bool) web.MiddlewareFunc {
	return func(r *web.Request, next web.Next) *web.Response {
		if !isOn(services.From(r).Koel) {
			return web.Abort(http.StatusNotFound)
		}

		return next(r)
	}
}
