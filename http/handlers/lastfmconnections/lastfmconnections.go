// Package lastfmconnections connects the user's Last.fm account and disconnects it.
package lastfmconnections

import (
	"net/http"

	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/services"
	"app/services/lastfm"
	"app/services/users"
)

// Create answers with the address to open, where Last.fm asks the user to allow Koel.
func Create(r *web.Request) *web.Response {
	if !services.From(r).Koel.HasLastFMCredentials() {
		return web.Abortf(http.StatusNotImplemented, "Koel is not configured to use with Last.fm yet.")
	}

	url, err := lastfm.ConnectURL(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"url": url})
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.LastFMSessionKey]()
	if err != nil {
		return web.Fail(err)
	}

	if err := users.SaveLastFMSessionKey(r, *r.User[models.User](), input.Key); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Destroy(r *web.Request) *web.Response {
	if err := users.SaveLastFMSessionKey(r, *r.User[models.User](), ""); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
