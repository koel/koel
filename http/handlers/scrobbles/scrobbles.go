// Package scrobbles sends finished plays to the services the user connected.
package scrobbles

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/http/requests"
	"app/jobs"
	"app/models"
	"app/policies"
	"app/services/scrobbling"
)

func Store(r *web.Request) *web.Response {
	song, err := model.FromRoute[models.Song](r, "song")
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[requests.Scrobble]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.StreamSong(&song)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &song, "artist"); err != nil {
		return web.Fail(err)
	}

	user := *r.User[models.User]()
	if !song.IsScrobbleable() || !scrobbling.IsConnected(r, user) {
		return web.NoContent()
	}

	if _, err := queue.Dispatch(r, jobs.Scrobble{User: user, Song: song, Timestamp: *input.Timestamp}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
