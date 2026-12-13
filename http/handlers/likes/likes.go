// Package likes marks and unmarks several songs at once, for older clients.
package likes

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/enums"
	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/services/favorites"
)

func Store(r *web.Request) *web.Response {
	songIDs, err := accessibleSongs(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := favorites.Add(r, *r.User[models.User](), enums.FavoritePlayable, songIDs); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Destroy(r *web.Request) *web.Response {
	songIDs, err := accessibleSongs(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := favorites.Remove(r, *r.User[models.User](), enums.FavoritePlayable, songIDs); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func accessibleSongs(r *web.Request) ([]string, error) {
	input, err := r.Validate[requests.ExistingSongs]()
	if err != nil {
		return nil, err
	}

	songIDs, err := repositories.GetIDsOfFavoriteables(r, enums.FavoritePlayable, input.Songs)
	if err != nil {
		return nil, err
	}

	return songIDs, auth.Authorize(r, policies.AccessFavoriteables(enums.FavoritePlayable, songIDs))
}
