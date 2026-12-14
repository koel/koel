package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/policies"
	"app/services"
	"app/services/license"
	"app/services/songstorage"
)

// MayUpload turns away who may not upload before their file is read.
var MayUpload = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, policies.Upload()); err != nil {
		return web.Fail(err)
	}

	supported, err := songstorage.IsSupported(r, services.From(r).Koel.StorageDriver)
	if err != nil {
		return web.Fail(err)
	}

	if !supported {
		return web.Fail(license.ErrPlusRequired)
	}

	return next(r)
})
