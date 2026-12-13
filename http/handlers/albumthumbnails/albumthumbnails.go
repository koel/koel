package albumthumbnails

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/resources"
	"app/services/library"
)

func Show(r *web.Request) *web.Response {
	album, err := model.FromRoute[models.Album](r, "album")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AccessAlbum(&album)); err != nil {
		return web.Fail(err)
	}

	thumbnail, err := library.AlbumThumbnail(r, album)
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.AlbumThumbnail(thumbnail, view))
}
