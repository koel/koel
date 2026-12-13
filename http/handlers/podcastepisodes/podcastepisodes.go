package podcastepisodes

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/podcasts"
)

// Index gives the newest episodes first, after checking the feed when asked to.
func Index(r *web.Request) *web.Response {
	podcast, err := repositories.FindPodcast(r, r.PathValue("podcast"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewPodcast(&podcast)); err != nil {
		return web.Fail(err)
	}

	options, err := r.Query[requests.EpisodeOptions]()
	if err != nil {
		return web.Fail(err)
	}

	if options.Refresh {
		if err := podcasts.Refresh(r, podcast); err != nil {
			return web.Fail(err)
		}
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	episodes, err := repositories.GetEpisodesOfPodcast(r, view.Viewer, podcast.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Songs(episodes, view))
}
