package playlists

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/playlists"
)

func Index(r *web.Request) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	found, err := repositories.GetPlaylistsOfViewer(r, view.Viewer)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Playlists(found, view))
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.StorePlaylist]()
	if err != nil {
		return web.Fail(err)
	}

	playlist, err := playlists.Create(r, *r.User[models.User](), input.Details(), input.Selection(), input.Songs)
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resourceOf(r, playlist.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	playlist, err := ownPlaylist(r)
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[requests.UpdatePlaylist]()
	if err != nil {
		return web.Fail(err)
	}

	if err := playlists.Update(r, &playlist, *r.User[models.User](), input.Details(), input.Selection()); err != nil {
		return web.Fail(err)
	}

	resource, err := resourceOf(r, playlist.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource)
}

func Destroy(r *web.Request) *web.Response {
	playlist, err := ownPlaylist(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := playlists.Delete(r, &playlist); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func ownPlaylist(r *web.Request) (models.Playlist, error) {
	playlist, err := repositories.GetPlaylistForUser(r, *r.User[models.User](), r.PathValue("playlist"))
	if err != nil {
		return playlist, err
	}

	return playlist, auth.Authorize(r, policies.OwnPlaylist(&playlist))
}

func resourceOf(r *web.Request, id string) (resources.PlaylistResource, error) {
	view, err := resources.ViewOf(r)
	if err != nil {
		return resources.PlaylistResource{}, err
	}

	playlist, err := repositories.GetPlaylistForUser(r, view.Viewer.User, id)
	if err != nil {
		return resources.PlaylistResource{}, err
	}

	return resources.Playlist(playlist, view), nil
}
