package podcasts

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/podcasts"
)

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[requests.PodcastFilters]()
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	subscriptions, err := repositories.GetPodcastSubscriptions(r, view.Viewer, filters.FavoritesOnly)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Podcasts(subscriptions))
}

func Show(r *web.Request) *web.Response {
	podcast, err := repositories.FindPodcast(r, r.PathValue("podcast"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewPodcast(&podcast)); err != nil {
		return web.Fail(err)
	}

	resource, err := resourceOf(r, podcast.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.StorePodcast]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CreatePodcast()); err != nil {
		return web.Fail(err)
	}

	podcast, isNew, err := podcasts.Add(r, input.URL, *r.User[models.User]())
	if errors.Is(err, podcasts.ErrAppleFeedNotFound) {
		return web.Invalid("url", "Couldn't find this podcast's feed on Apple Podcasts.")
	}
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resourceOf(r, podcast.ID)
	if err != nil {
		return web.Fail(err)
	}

	if isNew {
		return web.JSON(resource).WithStatus(http.StatusCreated)
	}

	return web.JSON(resource)
}

func resourceOf(r *web.Request, id string) (resources.PodcastResource, error) {
	view, err := resources.ViewOf(r)
	if err != nil {
		return resources.PodcastResource{}, err
	}

	subscription, err := repositories.GetPodcastSubscription(r, view.Viewer, id)
	if err != nil {
		return resources.PodcastResource{}, err
	}

	return resources.Podcast(subscription), nil
}
