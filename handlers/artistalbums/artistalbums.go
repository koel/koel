package artistalbums

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/resources"
)

func Index(r *web.Request) *web.Response {
	artist, err := model.FromRoute[models.Artist](r, "artist")
	if err != nil {
		return web.Fail(err)
	}

	albums, err := model.Related[models.Album](&artist, "albums").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	albumResources := make([]resources.AlbumResource, 0, len(albums))
	for _, album := range albums {
		albumResources = append(albumResources, resources.Album(album))
	}

	return web.JSON(albumResources)
}
