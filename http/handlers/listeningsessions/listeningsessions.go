// Package listeningsessions starts, shows and ends Listen Together sessions.
package listeningsessions

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/resources"
	"app/services/broadcasting"
	"app/services/listeningsessions"
	"app/services/viewers"
)

func Store(r *web.Request) *web.Response {
	serverTime := date.Now(r).UnixMilli()
	if !broadcasting.ReachesBrowsers(r) {
		return web.Abort(http.StatusServiceUnavailable)
	}

	input, err := r.Validate[requests.StartListeningSession]()
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	token, err := listeningsessions.Start(r, viewer, input.Songs, input.Playback())
	if err != nil {
		return web.Fail(err)
	}

	return Respond(r, token, serverTime).WithStatus(http.StatusCreated)
}

func Show(r *web.Request) *web.Response {
	return Respond(r, r.PathValue("token"), date.Now(r).UnixMilli())
}

func Destroy(r *web.Request) *web.Response {
	user := *r.User[models.User]()
	session, err := listeningsessions.FindForMemberEvenIdle(r, r.PathValue("token"), user)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.EndListeningSession(&session)); err != nil {
		return web.Fail(err)
	}

	if err := listeningsessions.End(r, session.Token, user); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Respond shows a member the session. Reading it while it plays keeps it from going idle.
func Respond(r *web.Request, token string, serverTime int64) *web.Response {
	session, err := listeningsessions.FindForMember(r, token, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	if err := listeningsessions.KeepAlive(r, session); err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resources.ListeningSession(r, session, serverTime, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource)
}
