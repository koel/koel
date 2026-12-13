package albums

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/resources"
)

func Show(r *web.Request) *web.Response {
	album, err := model.Query[models.Album]().
		WithQuery("songs", func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
			return songs.OrderBy("disc").OrderBy("track").OrderBy("title")
		}).
		FromRoute(r, "album")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Album(album))
}
