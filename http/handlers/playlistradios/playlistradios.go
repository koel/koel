package playlistradios

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/repositories"
	"app/services/playlistradios"
)

func Show(r *web.Request) *web.Response {
	playlist, err := ownPlaylist(r)
	if err != nil {
		return web.Fail(err)
	}

	radio, err := repositories.FindRadioOfPlaylist(r, playlist.ID)
	if err != nil {
		return web.Fail(err)
	}

	return Link(r, radio)
}

func Store(r *web.Request) *web.Response {
	playlist, err := ownPlaylist(r)
	if err != nil {
		return web.Fail(err)
	}

	radio, err := playlistradios.Start(r, playlist)
	if err != nil {
		return web.Fail(err)
	}

	return Link(r, &radio)
}

func Destroy(r *web.Request) *web.Response {
	playlist, err := ownPlaylist(r)
	if err != nil {
		return web.Fail(err)
	}

	radio, err := repositories.FindRadioOfPlaylist(r, playlist.ID)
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

// Link answers with the station's address, which is null when the station is off.
func Link(r *web.Request, radio *models.PlaylistRadio) *web.Response {
	if radio == nil {
		return web.JSON(map[string]any{"url": nil})
	}

	url, err := playlistradios.StreamURL(r, *radio)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"url": url})
}

func ownPlaylist(r *web.Request) (models.Playlist, error) {
	playlist, err := repositories.GetPlaylistForUser(r, *r.User[models.User](), r.PathValue("playlist"))
	if err != nil {
		return playlist, err
	}

	return playlist, auth.Authorize(r, policies.OwnPlaylist(&playlist))
}
