package favoritesradios

import (
	"go.laravel.com/web"

	playlistradiohandlers "app/http/handlers/playlistradios"
	"app/models"
	"app/repositories"
	"app/services/playlistradios"
)

func Show(r *web.Request) *web.Response {
	radio, err := repositories.FindFavoritesRadio(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	return playlistradiohandlers.Link(r, radio)
}

func Store(r *web.Request) *web.Response {
	radio, err := playlistradios.StartFavorites(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	return playlistradiohandlers.Link(r, &radio)
}

func Destroy(r *web.Request) *web.Response {
	radio, err := repositories.FindFavoritesRadio(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	if radio != nil {
		if err := playlistradios.Stop(r, radio); err != nil {
			return web.Fail(err)
		}
	}

	return web.NoContent()
}
