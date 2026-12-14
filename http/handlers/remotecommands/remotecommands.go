// Package remotecommands passes commands of the remote control on to the user's other browsers.
package remotecommands

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/services/broadcasting"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.RelayRemoteCommand]()
	if err != nil {
		return web.Fail(err)
	}

	user := *r.User[models.User]()
	if err := broadcasting.RelayRemoteCommand(r, user, input.Browser, input.Name, input.Data); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
