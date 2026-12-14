package songsearches

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/repositories"
	"app/resources"
)

const limit = 500

func Index(r *web.Request) *web.Response {
	input, err := r.Query[requests.Search]()
	if err != nil {
		return web.Fail(err)
	}

	keywords, err := input.Keywords()
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.SearchSongs(r, view.Viewer, keywords, repositories.Window{Limit: limit})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Songs(songs, view))
}
