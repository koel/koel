package songs

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/resources"
)

func Index(r *web.Request) *web.Response {
	songs, err := model.Query[models.Song]().
		With("album").
		OrderBy("title").
		OrderBy("id").
		Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(songs.Map(resources.Song))
}
