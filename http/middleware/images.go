package middleware

import (
	"time"

	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

const imagesDiskRoute = "storage.images"

var foreverCached = middleware.CacheHeaders{Public: true, MaxAge: 365 * 24 * time.Hour, Immutable: true}

// CachedImages lets browsers keep the images disk's files for good: a changed image gets a new name.
var CachedImages = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	response := next(r)
	if !r.RouteIs(imagesDiskRoute) {
		return response
	}

	return foreverCached.Handle(r, func(*web.Request) *web.Response { return response })
})
