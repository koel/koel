package albums

import (
	"go.laravel.com/web"

	"app/repositories"
	"app/resources"
)

func Show(r *web.Request) *web.Response {
	album, err := repositories.FindAlbumWithSongs(r, r.PathValue("album"))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Album(album))
}
