package genres

import (
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/resources"
	"app/services/library"
	"app/services/viewers"
)

func Index(r *web.Request) *web.Response {
	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	summaries, err := library.GenreSummaries(r, viewer)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Genres(summaries))
}

func Show(r *web.Request) *web.Response {
	genre, err := repositories.FindGenreByRouteKey(r, r.PathValue("genre"))
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	summary, err := repositories.GetGenreSummary(r, viewer, genre)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Genre(summary))
}
