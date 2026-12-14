package radiostreamurls

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/repositories"
	"app/services"
	"app/services/audiourls"
)

func Show(r *web.Request) *web.Response {
	station, err := repositories.FindRadioStation(r, r.PathValue("radio_station"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AccessRadioStation(&station)); err != nil {
		return web.Fail(err)
	}

	url, err := audiourls.RadioStreamURL(r, station, *r.User[models.User](), services.OriginOf(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"url": url})
}
