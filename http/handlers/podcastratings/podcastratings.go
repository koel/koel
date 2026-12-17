// Package podcastratings gives podcasts the user's stars. A rating of 0 clears them.
package podcastratings

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/ratings"
)

func Update(r *web.Request) *web.Response {
	rating, err := requests.AuthorizedRating(r, "podcast", policies.AccessPodcast)
	if err != nil {
		return web.Fail(err)
	}

	if err := ratings.Rate[models.Podcast](r, *r.User[models.User](), r.PathValue("podcast"), rating); err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	subscription, err := repositories.GetPodcastSubscription(r, view.Viewer, r.PathValue("podcast"))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Podcast(subscription))
}
