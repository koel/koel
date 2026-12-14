// Package listeningsessionsongs has any member add, remove and reorder the songs of a Listen Together session.
package listeningsessionsongs

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/repositories"
	"app/resources"
	"app/services/listeningsessions"
)

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UpdateListeningSessionSongs]()
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := repositories.ViewerOf(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	version, err := listeningsessions.ReplaceSongs(r, r.PathValue("token"), viewer, input.Songs)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.ListeningSessionVersionResource{Version: version})
}
