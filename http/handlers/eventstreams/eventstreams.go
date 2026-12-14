// Package eventstreams keeps browsers up to date with live events.
package eventstreams

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/services/broadcasting"
	"app/services/eventstreams"
	"app/services/tokens"
)

func Show(r *web.Request) *web.Response {
	input, err := r.Query[requests.ListenToEvents]()
	if err != nil {
		return web.Fail(err)
	}

	token, err := tokens.Find(r, r.BearerToken())
	if err != nil {
		return web.Fail(err)
	}

	if token == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	listener := eventstreams.Listener{User: *r.User[models.User](), TokenID: token.ID, Browser: input.Browser}

	var last *eventstreams.Position
	if position, ok := eventstreams.ParsePosition(r.Header.Get("Last-Event-ID")); ok {
		last = &position
	}

	return web.EventStream{WithoutEndEvent: true, Stream: func(send func(web.Event) error) error {
		stream, err := broadcasting.Connect(r, listener, last)
		if err != nil {
			return err
		}
		defer stream.Close()

		for arrival := range stream.Arrivals(r) {
			event := web.Event{Name: arrival.Name, Data: arrival.Payload, ID: arrival.Position}
			if err := send(event); err != nil {
				return err
			}
		}

		return nil
	}}.Response()
}
