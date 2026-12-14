package songplayurls

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/services"
	"app/services/audiourls"
)

func Show(r *web.Request) *web.Response {
	song, err := repositories.FindSong(r, r.PathValue("song"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.StreamSong(&song)); err != nil {
		return web.Fail(err)
	}

	options, err := r.Query[requests.PlayURLOptions]()
	if err != nil {
		return web.Fail(err)
	}

	url, err := audiourls.SongPlayURL(r, song, *r.User[models.User](), options.Transcode, options.Lossless, services.OriginOf(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"url": url})
}
