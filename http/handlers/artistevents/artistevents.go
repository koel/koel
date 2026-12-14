package artistevents

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/resources"
	"app/services/ticketmaster"
)

func Index(r *web.Request) *web.Response {
	artist, err := model.FromRoute[models.Artist](r, "artist")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AccessArtist(&artist)); err != nil {
		return web.Fail(err)
	}

	events, areNearby := ticketmaster.FindEvents(r, artist, r.IP())

	return web.JSON(resources.ArtistEvents(events, areNearby))
}
