package ratings

import (
	"context"

	"go.laravel.com/web"

	"app/http/requests"
	"app/http/subsonicapi"
	"app/models"
	"app/repositories"
	"app/services/ratings"
	"app/services/subsonic"
	"app/services/viewers"
)

// Store rates the song, album or artist with the ID, whichever the user may access. A rating of 0 clears theirs.
func Store(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicRating](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	for _, kind := range []struct {
		filterIDs func(ctx context.Context, viewer repositories.Viewer, ids []string) ([]string, error)
		rate      func(ctx context.Context, user models.User, id string, stars int64) error
	}{
		{repositories.FilterAccessibleSongIDs, ratings.Rate[models.Song]},
		{repositories.FilterAccessibleAlbumIDs, ratings.Rate[models.Album]},
		{repositories.FilterAccessibleArtistIDs, ratings.Rate[models.Artist]},
	} {
		ids, err := kind.filterIDs(r, viewer, []string{input.ID})
		if err != nil {
			return web.Fail(err)
		}

		if len(ids) == 0 {
			continue
		}

		if err := kind.rate(r, viewer.User, input.ID, *input.Rating); err != nil {
			return web.Fail(err)
		}

		return subsonicapi.OK(r)
	}

	return web.Fail(subsonic.ErrNotFound)
}
