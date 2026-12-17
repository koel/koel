package podcasts

import (
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/http/subsonicapi"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/podcasts"
	"app/services/subsonic"
	"app/services/viewers"
)

func Index(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicPodcasts](r)
	if err != nil {
		return web.Fail(err)
	}

	found, err := getPodcasts(r, input.ID)
	if err != nil {
		return web.Fail(err)
	}

	channels := opensubsonic.MapTo(found, opensubsonic.PodcastChannelOf)
	if !input.IncludesEpisodes() {
		return subsonicapi.Answer(r, "podcasts", map[string]any{"channel": channels})
	}

	ids := opensubsonic.MapTo(found, func(podcast models.Podcast) string { return podcast.ID })
	episodes, err := repositories.GetEpisodesOfPodcasts(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	for i := range channels {
		channels[i].Episodes = opensubsonic.MapTo(episodes[channels[i].ID], opensubsonic.PodcastEpisodeOf)
	}

	return subsonicapi.Answer(r, "podcasts", map[string]any{"channel": channels})
}

// getPodcasts is empty for a podcast the user doesn't subscribe to.
func getPodcasts(r *web.Request, id *string) ([]models.Podcast, error) {
	user := *r.User[models.User]()
	if id == nil {
		return repositories.GetSubscribedPodcasts(r, user)
	}

	podcast, err := repositories.FindSubscribedPodcast(r, user, *id)
	if podcast == nil || err != nil {
		return nil, err
	}

	return []models.Podcast{*podcast}, nil
}

// NewestEpisodes are of the podcasts that the user subscribes to.
func NewestEpisodes(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicNewestEpisodes](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	count := 20
	if input.Count != nil {
		count = *input.Count
	}

	episodes, err := repositories.GetNewestEpisodes(r, viewer, count)
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.Answer(r, "newestPodcasts", map[string]any{
		"episode": opensubsonic.MapTo(episodes, opensubsonic.PodcastEpisodeOf),
	})
}

// Refresh goes on with the other podcasts when one fails.
func Refresh(r *web.Request) *web.Response {
	found, err := repositories.GetSubscribedPodcasts(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	for _, podcast := range found {
		if err := podcasts.Refresh(r, podcast); err != nil {
			slog.WarnContext(r, "A podcast couldn't be refreshed.", "podcast", podcast.ID, "error", err)
		}
	}

	return subsonicapi.OK(r)
}

func Store(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.StorePodcast](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CreatePodcast()); err != nil {
		return web.Fail(err)
	}

	if _, _, err := podcasts.Add(r, input.URL, *r.User[models.User]()); err != nil {
		return web.Fail(err)
	}

	return subsonicapi.OK(r)
}

// Destroy only ends the user's own subscription.
func Destroy(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicID](r)
	if err != nil {
		return web.Fail(err)
	}

	user := *r.User[models.User]()
	podcast, err := repositories.FindSubscribedPodcast(r, user, input.ID)
	if err != nil {
		return web.Fail(err)
	}

	if podcast == nil {
		return web.Fail(subsonic.NotFound("Podcast not found."))
	}

	if err := podcasts.Unsubscribe(r, user, podcast.ID); err != nil {
		return web.Fail(err)
	}

	return subsonicapi.OK(r)
}
