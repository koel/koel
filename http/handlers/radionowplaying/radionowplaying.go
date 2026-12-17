package radionowplaying

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/policies"
	"app/repositories"
	"app/services/radiostations"
)

func Show(r *web.Request) *web.Response {
	station, err := repositories.FindRadioStation(r, r.PathValue("radio_station"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AccessRadioStation(&station)); err != nil {
		return web.Fail(err)
	}

	nowPlaying, err := radiostations.GetNowPlaying(r, station)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(nowPlaying)
}
