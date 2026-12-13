// Package ratings gives songs, albums, artists and podcasts the user's stars. A rating of 0 clears them.
package ratings

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/ratings"
)

func UpdateSong(r *web.Request) *web.Response {
	view, err := rate(r, "song", policies.AccessSong)
	if err != nil {
		return web.Fail(err)
	}

	song, err := repositories.GetSongForViewer(r, view.Viewer, r.PathValue("song"))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Song(song, view))
}

func UpdateAlbum(r *web.Request) *web.Response {
	view, err := rate(r, "album", policies.AccessAlbum)
	if err != nil {
		return web.Fail(err)
	}

	album, err := repositories.GetAlbumForViewer(r, view.Viewer, r.PathValue("album"))
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resources.Album(album, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource)
}

func UpdateArtist(r *web.Request) *web.Response {
	view, err := rate(r, "artist", policies.AccessArtist)
	if err != nil {
		return web.Fail(err)
	}

	artist, err := repositories.GetArtistForViewer(r, view.Viewer, r.PathValue("artist"))
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resources.Artist(artist, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource)
}

func UpdatePodcast(r *web.Request) *web.Response {
	view, err := rate(r, "podcast", policies.AccessPodcast)
	if err != nil {
		return web.Fail(err)
	}

	subscription, err := repositories.GetPodcastSubscription(r, view.Viewer, r.PathValue("podcast"))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Podcast(subscription))
}

// rate rates the route's item, named by the parameter, when the user may access it.
func rate[T any](r *web.Request, parameter string, accessItem func(item *T) auth.Ability[models.User]) (resources.View, error) {
	item, err := model.FromRoute[T](r, parameter)
	if err != nil {
		return resources.View{}, err
	}

	input, err := r.Validate[requests.Rate]()
	if err != nil {
		return resources.View{}, err
	}

	if err := auth.Authorize(r, accessItem(&item)); err != nil {
		return resources.View{}, err
	}

	if err := ratings.Rate[T](r, *r.User[models.User](), r.PathValue(parameter), *input.Rating); err != nil {
		return resources.View{}, err
	}

	return resources.ViewOf(r)
}
