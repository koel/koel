package radionowplaying

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/policies"
	"app/repositories"
	"app/services/radio"
)

func Show(r *web.Request) *web.Response {
	station, err := repositories.FindRadioStation(r, r.PathValue("radio_station"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AccessRadioStation(&station)); err != nil {
		return web.Fail(err)
	}

	nowPlaying, err := radio.GetNowPlaying(r, station)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(nowPlaying)
}
