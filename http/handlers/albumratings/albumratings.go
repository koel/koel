// Package albumratings gives albums the user's stars. A rating of 0 clears them.
package albumratings

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/ratings"
)

func Update(r *web.Request) *web.Response {
	rating, err := requests.AuthorizedRating(r, "album", policies.AccessAlbum)
	if err != nil {
		return web.Fail(err)
	}

	if err := ratings.Rate[models.Album](r, *r.User[models.User](), r.PathValue("album"), rating); err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	album, err := repositories.GetAlbumForViewer(r, view.Viewer, r.PathValue("album"))
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resources.Album(album, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource)
}
