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
