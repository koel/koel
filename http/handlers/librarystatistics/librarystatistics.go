// Package librarystatistics answers with the figures on the user's library page.
package librarystatistics

import (
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services/statistics"
)

func Index(r *web.Request) *web.Response {
	viewer, err := repositories.ViewerOf(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	figures, err := statistics.LibraryOf(r, viewer)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(figures)
}
