package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/services"
)

// DownloadsAllowed hides the routes when ALLOW_DOWNLOAD is off.
var DownloadsAllowed = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).Koel.AllowsDownload {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
})

// RadioEnabled hides the routes when RADIO_ENABLED is off.
var RadioEnabled = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).Koel.UsesRadio {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
})

// PodcastsEnabled hides the routes when PODCASTS_ENABLED is off.
var PodcastsEnabled = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).Koel.UsesPodcasts {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
})

// EmbeddingAllowed hides the routes when EMBED_ENABLED is off.
var EmbeddingAllowed = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).Koel.AllowsEmbedding {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
})

// ITunesEnabled hides the routes when USE_ITUNES is off.
var ITunesEnabled = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).Koel.UsesITunes {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
})
