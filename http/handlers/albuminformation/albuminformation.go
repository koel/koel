package albuminformation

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
	album, err := model.FromRoute[models.Album](r, "album")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AccessAlbum(&album)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &album, "artist"); err != nil {
		return web.Fail(err)
	}

	information, busy := encyclopedia.OfAlbum(r, &album)
	if busy != nil && musicbrainz.CanQueueLookups(r) {
		if _, err := queue.Dispatch(r, jobs.FetchAlbumInformation{Album: album}); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(resources.AlbumInformation(r, album, information))
}
