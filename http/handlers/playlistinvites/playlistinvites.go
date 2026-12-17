package playlistinvites

import (
	"net/http"

	"go.laravel.com/web"

	"app/http/requests"
	"app/policies"
	"app/resources"
	"app/services/playlists"
)

// Store answers with a token that lets whoever holds it join the playlist.
func Store(r *web.Request) *web.Response {
	playlist, err := requests.AuthorizedPlaylist(r, policies.InvitePlaylistCollaborators)
	if err != nil {
		return web.Fail(err)
	}

	token, err := playlists.CreateCollaborationToken(r, playlist)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.PlaylistCollaborationToken(token)).WithStatus(http.StatusCreated)
}
