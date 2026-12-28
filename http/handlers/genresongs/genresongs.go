package genresongs

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/repositories"
	"app/resources"
)

func Index(r *web.Request) *web.Response {
	genre, err := repositories.FindGenreByRouteKey(r, r.PathValue("genre"))
	if err != nil {
		return web.Fail(err)
	}

	options, err := r.Query[requests.ListOptions]()
	if err != nil {
		return web.Fail(err)
	}

	sorts, err := options.ParseSort("songs.title_sort", repositories.ParseSongSorts)
	if err != nil {
		return web.Fail(err)
	}

	direction, err := options.Direction()
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	page, err := repositories.PaginateSongsInGenre(r, view.Viewer, genre, sorts, direction, requests.PageRequestOf(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Page(r, page, resources.Songs(page.Items, view)))
}

// Queue answers with songs of the genre to play.
func Queue(r *web.Request) *web.Response {
	genre, err := repositories.FindGenreByRouteKey(r, r.PathValue("genre"))
	if err != nil {
		return web.Fail(err)
	}

	options, err := r.Query[requests.QueueRandomly]()
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetSongsInGenre(r, view.Viewer, genre, options.Limit, options.Random)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Songs(songs, view))
}
