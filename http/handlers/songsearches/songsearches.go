package songsearches

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/resources"
	"app/services/searching"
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

	songs, err := searching.SearchSongs(r, view.Viewer, keywords, limit)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Songs(songs, view))
}
