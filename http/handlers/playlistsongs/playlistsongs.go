package playlistsongs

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

const smartPlaylistContent = "Smart playlist content is automatically generated"

func Index(r *web.Request) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	playlist, err := repositories.GetPlaylistForUser(r, view.Viewer.User, r.PathValue("playlist"))
	if err != nil {
		return web.Fail(err)
	}

	if playlist.IsSmart() {
		return smartPlaylistSongs(r, playlist, view)
	}

	if err := auth.Authorize(r, policies.CollaborateOnPlaylist(&playlist)); err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetSongsOfStandardPlaylist(r, view.Viewer, playlist)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.PlaylistSongs(r, songs, view))
}

func smartPlaylistSongs(r *web.Request, playlist models.Playlist, view resources.View) *web.Response {
	if err := auth.Authorize(r, policies.OwnPlaylist(&playlist)); err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetSongsOfSmartPlaylist(r, view.Viewer, playlist)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Songs(songs, view))
}

// Store answers with the songs given, and on Koel Plus with who added each one.
func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.AddPlaylistSongs]()
	if err != nil {
		return web.Fail(err)
	}

	playlist, err := standardPlaylist(r)
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetAccessibleSongs(r, view.Viewer, input.Songs)
	if err != nil {
		return web.Fail(err)
	}

	if err := playlists.AddSongs(r, playlist, view.Viewer.User, input.Songs, view.Viewer.IsPlus); err != nil {
		return web.Fail(err)
	}

	if !view.Viewer.IsPlus {
		return web.JSON(resources.Songs(songs, view))
	}

	playlistSongs, err := repositories.GetSongsInPlaylist(r, view.Viewer, playlist, input.Songs)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.PlaylistSongs(r, playlistSongs, view))
}

func Destroy(r *web.Request) *web.Response {
	input, err := r.Validate[requests.ExistingSongs]()
	if err != nil {
		return web.Fail(err)
	}

	playlist, err := standardPlaylist(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := playlists.RemoveSongs(r, playlist, *r.User[models.User](), input.Songs); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Move puts songs of the playlist before or after another one.
func Move(r *web.Request) *web.Response {
	input, err := r.Validate[requests.MovePlaylistSongs]()
	if err != nil {
		return web.Fail(err)
	}

	user := *r.User[models.User]()
	playlist, err := repositories.GetPlaylistForUser(r, user, r.PathValue("playlist"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CollaborateOnPlaylist(&playlist)); err != nil {
		return web.Fail(err)
	}

	if err := playlists.MoveSongs(r, playlist, user, input.Songs, input.Target, input.Placement); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// standardPlaylist is the route's playlist, when the user may change its songs.
func standardPlaylist(r *web.Request) (models.Playlist, error) {
	playlist, err := repositories.GetPlaylistForUser(r, *r.User[models.User](), r.PathValue("playlist"))
	if err != nil {
		return playlist, err
	}

	if playlist.IsSmart() {
		return playlist, web.Errorf(http.StatusForbidden, smartPlaylistContent)
	}

	return playlist, auth.Authorize(r, policies.CollaborateOnPlaylist(&playlist))
}
