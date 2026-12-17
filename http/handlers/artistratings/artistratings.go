// Package artistratings gives artists the user's stars. A rating of 0 clears them.
package artistratings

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
	rating, err := requests.AuthorizedRating(r, "artist", policies.AccessArtist)
	if err != nil {
		return web.Fail(err)
	}

	if err := ratings.Rate[models.Artist](r, *r.User[models.User](), r.PathValue("artist"), rating); err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	artist, err := repositories.GetArtistForViewer(r, view.Viewer, r.PathValue("artist"))
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resources.Artist(artist, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource)
}
