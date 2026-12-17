// Package recentlyplayedsongs answers with the songs the user played last.
package recentlyplayedsongs

import (
	"go.laravel.com/web"

	"app/repositories"
	"app/resources"
)

const count = 128

func Index(r *web.Request) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetRecentlyPlayed(r, view.Viewer, count)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Songs(songs, view))
}
