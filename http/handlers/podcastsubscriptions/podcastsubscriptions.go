package podcastsubscriptions

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services/podcasts"
)

func Destroy(r *web.Request) *web.Response {
	podcast, err := repositories.FindPodcast(r, r.PathValue("podcast"))
	if err != nil {
		return web.Fail(err)
	}

	user := *r.User[models.User]()
	subscribed, err := repositories.IsSubscribedToPodcast(r, user, podcast.ID)
	if err != nil {
		return web.Fail(err)
	}

	if !subscribed {
		return web.Abort(http.StatusBadRequest)
	}

	if err := podcasts.Unsubscribe(r, user, podcast.ID); err != nil {
		return web.Fail(err)
	}

	return web.JSON([]any{})
}
