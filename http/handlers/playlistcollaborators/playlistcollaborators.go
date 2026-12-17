package playlistcollaborators

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/playlists"
)

// Index lists the owner and the collaborators.
func Index(r *web.Request) *web.Response {
	if _, err := model.FromRoute[models.Playlist](r, "playlist"); err != nil {
		return web.Fail(err)
	}

	playlist, err := requests.AuthorizedPlaylist(r, policies.CollaborateOnPlaylist)
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.PlaylistCollaborators(playlist.Members(), view))
}

func Destroy(r *web.Request) *web.Response {
	input, err := r.Validate[requests.RemovePlaylistCollaborator]()
	if err != nil {
		return web.Fail(err)
	}

	playlist, err := requests.AuthorizedPlaylist(r, policies.OwnPlaylist)
	if err != nil {
		return web.Fail(err)
	}

	collaborator, err := repositories.GetUserByPublicID(r, input.Collaborator)
	if err != nil {
		return web.Fail(err)
	}

	if err := playlists.RemoveCollaborator(r, playlist, collaborator); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
