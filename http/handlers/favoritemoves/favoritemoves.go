// Package favoritemoves reorders the user's favorite songs.
package favoritemoves

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/services/favorites"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.MoveFavorites]()
	if err != nil {
		return web.Fail(err)
	}

	if err := favorites.MoveSongs(r, *r.User[models.User](), input.Songs, input.Target, input.Placement); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
