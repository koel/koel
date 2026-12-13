// Package playlistfolderplaylists files playlists in a folder, and takes them out.
package playlistfolderplaylists

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/services/playlists"
)

func Store(r *web.Request) *web.Response {
	return move(r, playlists.AddPlaylistsToFolder)
}

func Destroy(r *web.Request) *web.Response {
	return move(r, playlists.MovePlaylistsToRoot)
}

func move(r *web.Request, change func(ctx context.Context, folder models.PlaylistFolder, playlistIDs []string) error) *web.Response {
	folder, err := model.FromRoute[models.PlaylistFolder](r, "playlist_folder")
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[requests.FolderPlaylists]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.OwnPlaylistFolder(&folder)); err != nil {
		return web.Fail(err)
	}

	if err := change(r, folder, input.Playlists); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
