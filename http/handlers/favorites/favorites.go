// Package favorites marks and unmarks several items of one type at once.
package favorites

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/services/favorites"
)

func Store(r *web.Request) *web.Response {
	input, err := accessibleItems(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := favorites.Add(r, *r.User[models.User](), input.Type, input.IDs); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Destroy(r *web.Request) *web.Response {
	input, err := accessibleItems(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := favorites.Remove(r, *r.User[models.User](), input.Type, input.IDs); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// accessibleItems leaves out the IDs that name nothing.
func accessibleItems(r *web.Request) (requests.Favoriteables, error) {
	input, err := r.Validate[requests.Favoriteables]()
	if err != nil {
		return input, err
	}

	if input.IDs, err = repositories.GetIDsOfFavoriteables(r, input.Type, input.IDs); err != nil {
		return input, err
	}

	return input, auth.Authorize(r, policies.AccessFavoriteables(input.Type, input.IDs))
}
