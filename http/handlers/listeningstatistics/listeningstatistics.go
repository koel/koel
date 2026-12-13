// Package listeningstatistics answers with what the user listened to within a period.
package listeningstatistics

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/http/requests"
	"app/repositories"
	"app/resources"
	"app/services/statistics"
)

func Index(r *web.Request) *web.Response {
	options, err := r.Query[requests.ListeningStatistics]()
	if err != nil {
		return web.Fail(err)
	}

	timezone, err := time.LoadLocation(options.Timezone)
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	listening, err := statistics.ListeningOf(r, view.Viewer.User, options.Period)
	if err != nil {
		return web.Fail(err)
	}

	items, err := getTopItems(r, view.Viewer, listening)
	if err != nil {
		return web.Fail(err)
	}

	streak := statistics.StreakOf(listening.PlayedHours, date.Now(r), timezone)
	resource, err := resources.ListeningStatistics(listening, items, streak, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource)
}

func getTopItems(ctx context.Context, viewer repositories.Viewer, listening statistics.Listening) (resources.TopItems, error) {
	var items resources.TopItems
	var err error

	if items.Songs, err = repositories.GetSongsInOrder(ctx, viewer, listening.SongIDs()); err != nil {
		return items, err
	}

	if items.Artists, err = repositories.GetArtistsInOrder(ctx, viewer, listening.ArtistIDs()); err != nil {
		return items, err
	}

	items.Albums, err = repositories.GetAlbumsInOrder(ctx, viewer, listening.AlbumIDs())

	return items, err
}
