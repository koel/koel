// Package plays registers what the user starts to play.
package plays

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/plays"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.ExistingSong]()
	if err != nil {
		return web.Fail(err)
	}

	song, err := repositories.FindSong(r, input.Song)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.StreamSong(&song)); err != nil {
		return web.Fail(err)
	}

	interaction, isFirst, err := plays.Register(r, *r.User[models.User](), song)
	if err != nil {
		return web.Fail(err)
	}

	status := http.StatusOK
	if isFirst {
		status = http.StatusCreated
	}

	return web.JSON(resources.Interaction(interaction)).WithStatus(status)
}
