package artistinformation

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/policies"
	"app/resources"
	"app/services/encyclopedia"
	"app/services/musicbrainz"
)

// Show leaves the rest of the lookup to the queue when MusicBrainz is too busy.
func Show(r *web.Request) *web.Response {
	artist, err := model.FromRoute[models.Artist](r, "artist")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AccessArtist(&artist)); err != nil {
		return web.Fail(err)
	}

	information, busy := encyclopedia.OfArtist(r, &artist)
	if busy != nil && musicbrainz.CanQueueLookups(r) {
		if _, err := queue.Dispatch(r, jobs.FetchArtistInformation{Artist: artist}); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(resources.ArtistInformation(r, artist, information))
}
