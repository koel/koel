package radiostreams

import (
	"io"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/policies"
	"app/repositories"
	"app/services/radio"
)

// Show relays the station. One that can't be reached gives an empty stream, as in PHP Koel.
func Show(r *web.Request) *web.Response {
	station, err := repositories.FindRadioStation(r, r.PathValue("radio_station"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AccessRadioStation(&station)); err != nil {
		return web.Fail(err)
	}

	return web.Stream(func(listener io.Writer) error {
		ctx, stop := radio.UntilShutdown(r)
		defer stop()

		return radio.Relay(ctx, station, listener)
	}).
		WithHeader("Content-Type", "audio/mpeg").
		WithHeader("Cache-Control", "no-cache, no-store")
}
