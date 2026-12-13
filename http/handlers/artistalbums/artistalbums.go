package artistalbums

import (
	"go.laravel.com/web"

	"app/repositories"
	"app/resources"
)

func Index(r *web.Request) *web.Response {
	artist, err := repositories.FindArtist(r, r.PathValue("artist"))
	if err != nil {
		return web.Fail(err)
	}

	albums, err := repositories.GetAlbumsOfArtist(r, artist)
	if err != nil {
		return web.Fail(err)
	}

	albumResources := make([]resources.AlbumResource, 0, len(albums))
	for _, album := range albums {
		albumResources = append(albumResources, resources.Album(album))
	}

	return web.JSON(albumResources)
}
