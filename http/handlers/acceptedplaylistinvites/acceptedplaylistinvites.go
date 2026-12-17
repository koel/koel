package acceptedplaylistinvites

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/repositories"
	"app/resources"
	"app/services/playlists"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.AcceptPlaylistInvite]()
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	joined, err := playlists.AcceptInvite(r, view.Viewer.User, input.Token)
	if err != nil {
		return web.Fail(err)
	}

	playlist, err := repositories.GetPlaylistForUser(r, view.Viewer.User, joined.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Playlist(playlist, view))
}
