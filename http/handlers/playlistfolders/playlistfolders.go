package playlistfolders

import (
	"errors"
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

func Index(r *web.Request) *web.Response {
	folders, err := repositories.GetPlaylistFoldersOfUser(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.PlaylistFolders(folders))
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.StorePlaylistFolder]()
	if err != nil {
		return web.Fail(err)
	}

	folder, err := playlists.CreateFolder(r, *r.User[models.User](), input.Name, input.ParentID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.PlaylistFolder(folder)).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	folder, err := model.FromRoute[models.PlaylistFolder](r, "playlist_folder")
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[requests.UpdatePlaylistFolder]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.OwnPlaylistFolder(&folder)); err != nil {
		return web.Fail(err)
	}

	err = playlists.UpdateFolder(r, &folder, input.Name, input.ParentID)
	if errors.Is(err, playlists.ErrFolderCycle) {
		return web.Invalid("parent_id", err.Error())
	}

	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.PlaylistFolder(folder))
}

func Destroy(r *web.Request) *web.Response {
	folder, err := model.FromRoute[models.PlaylistFolder](r, "playlist_folder")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.OwnPlaylistFolder(&folder)); err != nil {
		return web.Fail(err)
	}

	if err := playlists.DeleteFolder(r, &folder); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
