// Package songratings gives songs the user's stars. A rating of 0 clears them.
package songratings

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
	rating, err := requests.AuthorizedRating(r, "song", policies.AccessSong)
	if err != nil {
		return web.Fail(err)
	}

	if err := ratings.Rate[models.Song](r, *r.User[models.User](), r.PathValue("song"), rating); err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	song, err := repositories.GetSongForViewer(r, view.Viewer, r.PathValue("song"))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Song(song, view))
}
