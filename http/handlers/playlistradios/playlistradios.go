package playlistradios

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/services/playlistradios"
)

// FindSource finds what the route's station plays.
type FindSource func(r *web.Request) (models.RadioSource, error)

func Playlist(r *web.Request) (models.RadioSource, error) {
	playlist, err := requests.AuthorizedPlaylist(r, policies.OwnPlaylist)

	return models.RadioSourceOfPlaylist(playlist), err
}

func Favorites(r *web.Request) (models.RadioSource, error) {
	return models.RadioSourceOfFavorites(*r.User[models.User]()), nil
}

func Library(r *web.Request) (models.RadioSource, error) {
	return models.RadioSourceOfLibrary(*r.User[models.User]()), nil
}

func Genre(r *web.Request) (models.RadioSource, error) {
	genre, err := repositories.GetGenre(r, r.PathValue("genre"))

	return models.RadioSourceOfGenre(genre, *r.User[models.User]()), err
}

func Artist(r *web.Request) (models.RadioSource, error) {
	artist, err := model.FromRoute[models.Artist](r, "artist")
	if err != nil {
		return nil, err
	}

	return models.RadioSourceOfArtist(artist, *r.User[models.User]()), auth.Authorize(r, policies.AccessArtist(&artist))
}

func Show(findSource FindSource) web.Handler {
	return func(r *web.Request) *web.Response {
		source, err := findSource(r)
		if err != nil {
			return web.Fail(err)
		}

		radio, err := repositories.FindRadioOfSource(r, source)
		if err != nil {
			return web.Fail(err)
		}

		return link(r, radio)
	}
}

func Store(findSource FindSource) web.Handler {
	return func(r *web.Request) *web.Response {
		source, err := findSource(r)
		if err != nil {
			return web.Fail(err)
		}

		radio, err := playlistradios.Start(r, source)
		if err != nil {
			return web.Fail(err)
		}

		return link(r, &radio)
	}
}

func Destroy(findSource FindSource) web.Handler {
	return func(r *web.Request) *web.Response {
		source, err := findSource(r)
		if err != nil {
			return web.Fail(err)
		}

		radio, err := repositories.FindRadioOfSource(r, source)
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
}

// link answers with the station's address, which is null when the station is off.
func link(r *web.Request, radio *models.PlaylistRadio) *web.Response {
	if radio == nil {
		return web.JSON(map[string]any{"url": nil})
	}

	url, err := playlistradios.StreamURL(r, *radio)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"url": url})
}
