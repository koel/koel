package genres

import (
	"go.laravel.com/web"

	"app/http/subsonicapi"
	"app/models"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/library"
	"app/services/viewers"
	"app/values"
)

func Index(r *web.Request) *web.Response {
	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	summaries, err := library.GenreSummaries(r, viewer)
	if err != nil {
		return web.Fail(err)
	}

	albumCounts, err := repositories.CountAlbumsByGenre(r, viewer)
	if err != nil {
		return web.Fail(err)
	}

	genres := opensubsonic.MapTo(summaries, func(genre values.GenreSummary) opensubsonic.Genre {
		return opensubsonic.GenreOf(genre, albumCounts[genre.PublicID])
	})

	return subsonicapi.Answer(r, "genres", map[string]any{"genre": genres})
}
