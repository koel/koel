// Package stars marks songs, albums and artists as Koel's favorites. IDs the user may not access are ignored.
package stars

import (
	"go.laravel.com/web"

	"app/enums"
	"app/http/requests"
	"app/http/subsonicapi"
	"app/models"
	"app/repositories"
	"app/services/favorites"
	"app/services/viewers"
)

func Store(r *web.Request) *web.Response {
	return changeFavorites(r, favorites.Add)
}

func Destroy(r *web.Request) *web.Response {
	return changeFavorites(r, favorites.Remove)
}

func changeFavorites(r *web.Request, change favorites.Change) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicStars](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	songIDs, err := repositories.FilterAccessibleSongIDs(r, viewer, input.SongIDs)
	if err != nil {
		return web.Fail(err)
	}

	albumIDs, err := repositories.FilterAccessibleAlbumIDs(r, viewer, input.AlbumIDs)
	if err != nil {
		return web.Fail(err)
	}

	artistIDs, err := repositories.FilterAccessibleArtistIDs(r, viewer, input.ArtistIDs)
	if err != nil {
		return web.Fail(err)
	}

	err = favorites.ChangeTogether(r, viewer.User, change, map[enums.FavoriteableType][]string{
		enums.FavoritePlayable: songIDs,
		enums.FavoriteAlbum:    albumIDs,
		enums.FavoriteArtist:   artistIDs,
	})
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.OK(r)
}
