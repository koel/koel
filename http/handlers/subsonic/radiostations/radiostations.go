package radiostations

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/http/rest"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/radio"
	"app/services/viewers"
)

func Index(r *web.Request) *web.Response {
	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	stations, err := repositories.GetRadioStations(r, viewer)
	if err != nil {
		return web.Fail(err)
	}

	return rest.Answer(r, "internetRadioStations", map[string]any{
		"internetRadioStation": opensubsonic.MapTo(stations, opensubsonic.InternetRadioStationOf),
	})
}

func Store(r *web.Request) *web.Response {
	input, err := rest.Input[requests.CreateSubsonicRadioStation](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CreateRadioStation()); err != nil {
		return web.Fail(err)
	}

	if _, err := radio.Create(r, *r.User[models.User](), input.Details()); err != nil {
		return web.Fail(err)
	}

	return rest.OK(r)
}

func Update(r *web.Request) *web.Response {
	input, err := rest.Input[requests.UpdateSubsonicRadioStation](r)
	if err != nil {
		return web.Fail(err)
	}

	station, err := getStation(r, input.ID, policies.EditRadioStation)
	if err != nil {
		return web.Fail(err)
	}

	if err := radio.Update(r, &station, input.DetailsOf(station)); err != nil {
		return web.Fail(err)
	}

	return rest.OK(r)
}

func Destroy(r *web.Request) *web.Response {
	input, err := rest.Input[requests.SubsonicID](r)
	if err != nil {
		return web.Fail(err)
	}

	station, err := getStation(r, input.ID, policies.DeleteRadioStation)
	if err != nil {
		return web.Fail(err)
	}

	if err := radio.Delete(r, &station); err != nil {
		return web.Fail(err)
	}

	return rest.OK(r)
}

func getStation(r *web.Request, id string, allow func(station *models.RadioStation) auth.Ability[models.User]) (models.RadioStation, error) {
	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return models.RadioStation{}, err
	}

	station, err := repositories.GetRadioStation(r, viewer, id)
	if err != nil {
		return models.RadioStation{}, err
	}

	return station, auth.Authorize(r, allow(&station))
}
