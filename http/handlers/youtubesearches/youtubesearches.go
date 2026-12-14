package youtubesearches

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/resources"
	"app/services/youtube"
)

// Show finds nothing when YouTube doesn't answer.
func Show(r *web.Request) *web.Response {
	song, err := model.FromRoute[models.Song](r, "song")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.StreamSong(&song)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &song, "artist"); err != nil {
		return web.Fail(err)
	}

	videos, err := youtube.FindVideos(r, song, r.User[models.User]().OrganizationID, r.URL.Query().Get("pageToken"))
	if err != nil {
		laravel.Report(r, err)
	}

	return web.JSON(resources.YouTubeVideos(videos))
}
