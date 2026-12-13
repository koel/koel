// Package listenbrainztokens connects the user's ListenBrainz account and disconnects it.
package listenbrainztokens

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/services/users"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.ListenBrainzToken]()
	if err != nil {
		return web.Fail(err)
	}

	if err := users.SaveListenBrainzToken(r, *r.User[models.User](), input.Token); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Destroy(r *web.Request) *web.Response {
	if err := users.SaveListenBrainzToken(r, *r.User[models.User](), ""); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
