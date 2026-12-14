package artistinformation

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
	artist, err := model.FromRoute[models.Artist](r, "artist")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AccessArtist(&artist)); err != nil {
		return web.Fail(err)
	}

	information, err := jobs.LookUpArtist(r, &artist)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.ArtistInformation(r, artist, information))
}
