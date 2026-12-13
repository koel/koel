// Package favoritetoggles marks an item as a favorite, or unmarks one that's a favorite already.
package favoritetoggles

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/enums"
	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/favorites"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.ToggleFavorite]()
	if err != nil {
		return web.Fail(err)
	}

	existing, err := repositories.GetIDsOfFavoriteables(r, input.Type, []string{input.ID})
	if err != nil {
		return web.Fail(err)
	}

	if len(existing) == 0 {
		return web.Abort(http.StatusNotFound)
	}

	return toggle(r, input.Type, input.ID)
}

// Like is the route for songs alone that older clients call.
func Like(r *web.Request) *web.Response {
	input, err := r.Validate[requests.ExistingSong]()
	if err != nil {
		return web.Fail(err)
	}

	return toggle(r, enums.FavoritePlayable, input.Song)
}

func toggle(r *web.Request, itemType enums.FavoriteableType, id string) *web.Response {
	if err := auth.Authorize(r, policies.AccessFavoriteables(itemType, []string{id})); err != nil {
		return web.Fail(err)
	}

	favorite, err := favorites.Toggle(r, *r.User[models.User](), itemType, id)
	if err != nil {
		return web.Fail(err)
	}

	if favorite == nil {
		return web.NoContent()
	}

	return web.JSON(resources.Favorite(*favorite)).WithStatus(http.StatusCreated)
}
