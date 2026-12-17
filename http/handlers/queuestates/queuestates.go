// Package queuestates saves and restores the user's queue.
package queuestates

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/repositories"
	"app/resources"
	"app/services/playqueues"
)

func Show(r *web.Request) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	state, err := repositories.GetQueueStateOfViewer(r, view.Viewer)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.QueueState(state, view))
}

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UpdateQueueState]()
	if err != nil {
		return web.Fail(err)
	}

	if err := playqueues.SaveSongs(r, *r.User[models.User](), input.Songs); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
