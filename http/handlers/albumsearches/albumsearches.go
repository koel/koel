package albumsearches

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/repositories"
	"app/resources"
)

const limit = 100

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

	albums, err := repositories.SearchAlbums(r, view.Viewer, keywords, input.FavoritesOnly, repositories.Window{Limit: limit})
	if err != nil {
		return web.Fail(err)
	}

	data, err := resources.Albums(albums, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}
