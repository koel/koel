// Package listeningsessionmembers has users join and leave Listen Together sessions.
package listeningsessionmembers

import (
	"go.laravel.com/date"
	"go.laravel.com/web"

	sessionhandlers "app/http/handlers/listeningsessions"
	"app/http/requests"
	"app/models"
	"app/services/listeningsessions"
)

func Store(r *web.Request) *web.Response {
	serverTime := date.Now(r).UnixMilli()
	token := r.PathValue("token")
	if err := listeningsessions.Join(r, token, *r.User[models.User]()); err != nil {
		return web.Fail(err)
	}

	return sessionhandlers.Respond(r, token, serverTime)
}

func StoreWithCode(r *web.Request) *web.Response {
	serverTime := date.Now(r).UnixMilli()
	input, err := r.Validate[requests.JoinListeningSession]()
	if err != nil {
		return web.Fail(err)
	}

	token, err := listeningsessions.JoinWithCode(r, input.Code, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	return sessionhandlers.Respond(r, token, serverTime)
}

func Destroy(r *web.Request) *web.Response {
	if err := listeningsessions.Leave(r, r.PathValue("token"), *r.User[models.User]()); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
