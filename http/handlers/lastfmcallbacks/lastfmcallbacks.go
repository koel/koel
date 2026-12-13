// Package lastfmcallbacks is where Last.fm sends users back to after they allowed Koel to use their account.
package lastfmcallbacks

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/http/requests"
	"app/services/lastfm"
	"app/services/users"
)

func Show(r *web.Request) *web.Response {
	input, err := r.Query[requests.LastFMCallback]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := lastfm.PullUserOfConnectState(r, input.State)
	if err != nil {
		return web.Fail(err)
	}

	if user == nil {
		return web.Abortf(http.StatusForbidden, "Invalid or expired state.")
	}

	sessionKey, err := lastfm.SessionKeyFromToken(r, input.Token)
	if errors.Is(err, lastfm.ErrInvalidToken) {
		return web.Abortf(http.StatusInternalServerError, "Invalid token key.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := users.SaveLastFMSessionKey(r, *user, sessionKey); err != nil {
		return web.Fail(err)
	}

	return web.View("lastfm.callback", nil)
}
