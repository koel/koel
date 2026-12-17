package radiostations

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/radiostations"
	"app/services/viewers"
)

func Index(r *web.Request) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	stations, err := repositories.GetRadioStations(r, view.Viewer)
	if err != nil {
		return web.Fail(err)
	}

	data, err := resources.RadioStations(stations, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.SaveRadioStation]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CreateRadioStation()); err != nil {
		return web.Fail(err)
	}

	user := *r.User[models.User]()
	station, err := radiostations.Create(r, user, input.Details())
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resourceSeenBy(r, user, station.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource).WithStatus(http.StatusCreated)
}

// Update answers with the station as its owner sees it, whoever edits it.
func Update(r *web.Request) *web.Response {
	station, err := repositories.FindRadioStation(r, r.PathValue("radio_station"))
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[requests.SaveRadioStation]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.EditRadioStation(&station)); err != nil {
		return web.Fail(err)
	}

	if err := radiostations.Update(r, &station, input.Details()); err != nil {
		return web.Fail(err)
	}

	owner, err := repositories.FindUser(r, station.UserID)
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resourceSeenBy(r, *owner, station.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource)
}

func Destroy(r *web.Request) *web.Response {
	station, err := repositories.FindRadioStation(r, r.PathValue("radio_station"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeleteRadioStation(&station)); err != nil {
		return web.Fail(err)
	}

	if err := radiostations.Delete(r, &station); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func resourceSeenBy(r *web.Request, user models.User, id string) (resources.RadioStationResource, error) {
	viewer, err := viewers.Of(r, user)
	if err != nil {
		return resources.RadioStationResource{}, err
	}

	station, err := repositories.GetRadioStation(r, viewer, id)
	if err != nil {
		return resources.RadioStationResource{}, err
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return resources.RadioStationResource{}, err
	}

	return resources.RadioStation(station, view)
}
