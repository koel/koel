// Package nearbyevents answers with the upcoming events near the user of the artists they play the most.
package nearbyevents

import (
	"go.laravel.com/web"

	"app/models"
	"app/resources"
	"app/services/ticketmaster"
	"app/services/viewers"
)

func Index(r *web.Request) *web.Response {
	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	events, err := ticketmaster.FindNearbyEvents(r, viewer, r.IP())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.NearbyEvents(events))
}
