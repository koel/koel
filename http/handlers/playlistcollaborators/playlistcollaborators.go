package playlistcollaborators

import (
	"net/http"

	"go.laravel.com/auth"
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

	playlist, err := authorizedPlaylist(r, policies.CollaborateOnPlaylist)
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

	playlist, err := authorizedPlaylist(r, policies.OwnPlaylist)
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

// Invite answers with a token that lets whoever holds it join the playlist.
func Invite(r *web.Request) *web.Response {
	playlist, err := authorizedPlaylist(r, policies.InvitePlaylistCollaborators)
	if err != nil {
		return web.Fail(err)
	}

	token, err := playlists.CreateCollaborationToken(r, playlist)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.PlaylistCollaborationToken(token)).WithStatus(http.StatusCreated)
}

func Accept(r *web.Request) *web.Response {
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

func authorizedPlaylist(r *web.Request, ability func(*models.Playlist) auth.Ability[models.User]) (models.Playlist, error) {
	playlist, err := repositories.GetPlaylistForUser(r, *r.User[models.User](), r.PathValue("playlist"))
	if err != nil {
		return playlist, err
	}

	return playlist, auth.Authorize(r, ability(&playlist))
}
