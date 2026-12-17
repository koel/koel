package randomartists

import (
	"go.laravel.com/web"

	"app/repositories"
	"app/resources"
)

const count = 15

func Index(r *web.Request) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	artists, err := repositories.GetRandomArtists(r, view.Viewer, count)
	if err != nil {
		return web.Fail(err)
	}

	data, err := resources.Artists(artists, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}
