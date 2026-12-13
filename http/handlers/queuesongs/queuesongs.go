package queuesongs

import (
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/repositories"
	"app/resources"
)

// Index answers with songs to play, picked at random or by a sort.
func Index(r *web.Request) *web.Response {
	options, err := r.Query[requests.QueueSongs]()
	if err != nil {
		return web.Fail(err)
	}

	if options.Limit < 1 {
		return web.Invalid("limit", "The limit must be at least 1.")
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	var songs []models.Song

	switch options.Order {
	case "rand":
		songs, err = repositories.GetRandomSongs(r, view.Viewer, options.Limit)
	case "asc", "desc":
		sorts, ok := repositories.ParseSongSorts(options.Sort)
		if !ok {
			return web.Invalid("sort", "The selected sort is invalid.")
		}

		direction := db.Asc
		if options.Order == "desc" {
			direction = db.Desc
		}

		songs, err = repositories.GetSongsForQueue(r, view.Viewer, sorts, direction, options.Limit)
	default:
		return web.Invalid("order", "The selected order is invalid.")
	}

	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Songs(songs, view))
}
