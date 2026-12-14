// Package librarystatistics answers with the figures on the user's library page.
package librarystatistics

import (
	"go.laravel.com/web"

	"app/models"
	"app/services/statistics"
	"app/services/viewers"
)

func Index(r *web.Request) *web.Response {
	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	figures, err := statistics.LibraryOf(r, viewer)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(figures)
}
