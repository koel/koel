package songdownloads

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/audio"
	"app/http/requests"
	"app/policies"
	"app/repositories"
	"app/services/streamsources"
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

	source, err := streamsources.OfDownload(r, song)
	if err != nil {
		return web.Fail(err)
	}

	if source == nil {
		return web.Abort(http.StatusNotFound)
	}

	return audio.Attachment(r, *source)
}
