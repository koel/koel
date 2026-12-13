// Package playbackstatuses remembers what the user is playing, and how far they are.
package playbackstatuses

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/repositories"
	"app/services/queues"
)

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UpdatePlaybackStatus]()
	if err != nil {
		return web.Fail(err)
	}

	user := *r.User[models.User]()
	viewer, err := repositories.ViewerOf(r, user)
	if err != nil {
		return web.Fail(err)
	}

	song, err := repositories.GetSongForViewer(r, viewer, input.Song)
	if err != nil {
		return web.Fail(err)
	}

	if err := queues.SavePlaybackStatus(r, user, song, *input.Position); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
