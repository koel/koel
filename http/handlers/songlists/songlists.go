// Package songlists answers with fixed lists of the user's songs.
package songlists

import (
	"context"

	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/repositories"
	"app/resources"
)

const recentlyPlayedCount = 128

func RecentlyPlayed(r *web.Request) *web.Response {
	return list(r, func(ctx context.Context, viewer repositories.Viewer) ([]models.Song, error) {
		return repositories.GetRecentlyPlayed(ctx, viewer, recentlyPlayedCount)
	})
}

func Favorites(r *web.Request) *web.Response {
	return list(r, repositories.GetFavoriteSongs)
}

func ByIDs(r *web.Request) *web.Response {
	input, err := r.Validate[requests.SongIDs]()
	if err != nil {
		return web.Fail(err)
	}

	return list(r, func(ctx context.Context, viewer repositories.Viewer) ([]models.Song, error) {
		return repositories.GetAccessibleSongs(ctx, viewer, input.IDs)
	})
}

func list(r *web.Request, get func(ctx context.Context, viewer repositories.Viewer) ([]models.Song, error)) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := get(r, view.Viewer)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Songs(songs, view))
}
