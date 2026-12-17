// Package songlists answers with the songs a client asks for by their IDs.
package songlists

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/repositories"
	"app/resources"
)

func ByIDs(r *web.Request) *web.Response {
	input, err := r.Validate[requests.SongIDs]()
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetAccessibleSongs(r, view.Viewer, input.IDs)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Songs(songs, view))
}
