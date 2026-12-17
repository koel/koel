// Package favoritesongs answers with the user's favorite songs.
package favoritesongs

import (
	"go.laravel.com/web"

	"app/repositories"
	"app/resources"
)

func Index(r *web.Request) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetFavoriteSongs(r, view.Viewer)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Songs(songs, view))
}
