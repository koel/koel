package hiddensongs

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/library"
)

func Index(r *web.Request) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetHiddenSongs(r, view.Viewer)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Songs(songs, view))
}

func Store(r *web.Request) *web.Response {
	ids, err := accessibleSongIDs(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := library.HideSongs(r, *r.User[models.User](), ids); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Destroy(r *web.Request) *web.Response {
	ids, err := accessibleSongIDs(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := library.UnhideSongs(r, *r.User[models.User](), ids); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func accessibleSongIDs(r *web.Request) ([]string, error) {
	input, err := r.Validate[requests.ExistingSongs]()
	if err != nil {
		return nil, err
	}

	songs, err := repositories.GetSongsByIDs(r, input.Songs)
	if err != nil {
		return nil, err
	}

	return input.Songs, auth.Authorize(r, policies.AccessSongs(songs))
}
