package songdownloadurls

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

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

	if err := auth.Authorize(r, policies.DownloadSong(&song)); err != nil {
		return web.Fail(err)
	}

	url, err := audiourls.SongDownloadURL(r, song, *r.User[models.User](), services.OriginOf(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"url": url})
}
