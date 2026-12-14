package itunessongs

import (
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/services/itunes"
)

// Show sends the user to the song's page in the iTunes Store.
func Show(r *web.Request) *web.Response {
	input, err := r.Query[requests.ITunesSong]()
	if err != nil {
		return web.Fail(err)
	}

	album, err := model.FromRoute[models.Album](r, "album")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AccessAlbum(&album)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &album, "artist"); err != nil {
		return web.Fail(err)
	}

	page, err := itunes.FindTrackURL(r, input.Title, album)
	if err != nil {
		laravel.Report(r, err)
	}

	if page == "" {
		return web.Abortf(http.StatusNotFound, "Koel can't find such a song on iTunes Store.")
	}

	return web.Redirect(page)
}
