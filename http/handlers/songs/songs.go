package songs

import (
	"go.laravel.com/web"

	"app/repositories"
	"app/resources"
)

func Index(r *web.Request) *web.Response {
	songs, err := repositories.PaginateSongs(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(songs.Map(resources.Song))
}
