package artistalbums

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/resources"
)

func Index(r *web.Request) *web.Response {
	artist, err := model.FromRoute[models.Artist](r, "artist")
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	albums, err := repositories.GetAlbumsOfArtist(r, view.Viewer, artist)
	if err != nil {
		return web.Fail(err)
	}

	data, err := resources.Albums(albums, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}
