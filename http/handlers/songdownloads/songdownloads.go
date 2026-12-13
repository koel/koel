package songdownloads

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/policies"
	"app/repositories"
	"app/services/downloads"
)

func Show(r *web.Request) *web.Response {
	input, err := r.Query[requests.DownloadSongs]()
	if err != nil {
		return web.Fail(err)
	}

	song, err := repositories.FindSong(r, input.Songs[0])
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DownloadSong(&song)); err != nil {
		return web.Fail(err)
	}

	source, err := downloads.SourceOf(r, song)
	if err != nil {
		return web.Fail(err)
	}

	if source == nil {
		return web.Abort(http.StatusNotFound)
	}

	if source.IsRedirect() {
		return web.Redirect(source.RedirectURL)
	}

	return web.Download(source.Path, "")
}
