package albumsongs

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/resources"
)

func Index(r *web.Request) *web.Response {
	album, err := model.FromRoute[models.Album](r, "album")
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetSongsOnAlbum(r, view.Viewer, album)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Songs(songs, view))
}
