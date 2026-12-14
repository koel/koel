package albuminformation

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/policies"
	"app/resources"
)

func Show(r *web.Request) *web.Response {
	album, err := model.FromRoute[models.Album](r, "album")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AccessAlbum(&album)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &album, "artist"); err != nil {
		return web.Fail(err)
	}

	information, err := jobs.LookUpAlbum(r, &album)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.AlbumInformation(r, album, information))
}
