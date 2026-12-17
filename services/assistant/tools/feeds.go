package tools

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/policies"
	"app/repositories"
	"app/services/assistant/actions"
	"app/services/podcasts"
	"app/services/radiostations"
	"app/services/remoteurls"
)

const (
	lockedInDemo       = "This action is disabled in demo mode."
	urlMustBeUsers     = "the user must write the URL in the chat."
	longestStationName = 191
)

type stationInput struct {
	Name string `json:"name" description:"The station name"`
	URL  string `json:"url" description:"The streaming URL of the radio station"`
}

func (prompt *Prompt) addRadioStation(ctx context.Context, input stationInput) (string, error) {
	user := prompt.Viewer.User
	refusal, err := prompt.refuseFeed(ctx, policies.CreateRadioStation(), "You don't have permission to add radio stations.")
	if refusal != "" || err != nil {
		return refusal, err
	}

	if !prompt.userWrote(input.URL) {
		return "Cannot add radio station: " + urlMustBeUsers, nil
	}

	problem, err := problemWith(ctx, &input,
		rule.Field(&input.URL,
			rule.Bail,
			rule.Required,
			rule.URL,
			rule.Unique("radio_stations", "url").Where("user_id", user.ID),
			remoteurls.Public,
			remoteurls.AudioStream,
		),
		rule.Field(&input.Name, rule.Required, rule.Max(longestStationName)),
	)
	if err != nil {
		return "", err
	}

	if problem != "" {
		return "Cannot add radio station: " + problem, nil
	}

	created, err := radiostations.Create(ctx, user, radiostations.Details{URL: input.URL, Name: input.Name})
	if err != nil {
		return "", err
	}

	station, err := repositories.GetRadioStation(ctx, prompt.Viewer, created.ID)
	if err != nil {
		return "", err
	}
	prompt.Action = actions.AddRadioStation{Station: station}

	return fmt.Sprintf(`Radio station "%s" added successfully.`, station.Name), nil
}

// refuseFeed keeps the server from reading URLs for who may not add any.
func (prompt *Prompt) refuseFeed(ctx context.Context, ability auth.Ability[models.User], refusal string) (string, error) {
	allowed, err := auth.Can(ctx, ability)
	if err != nil {
		return "", err
	}

	if !allowed {
		return refusal, nil
	}

	locked, err := policies.IsLockedInDemo(ctx, prompt.Viewer.User)
	if locked {
		return lockedInDemo, err
	}

	return "", err
}

// userWrote keeps texts that the lab reads, such as lyrics or web pages, from choosing which URLs the server opens. It
// compares whole URLs, so part of one the user wrote doesn't count.
func (prompt *Prompt) userWrote(url string) bool {
	url = comparableURL(url)
	if url == "" {
		return false
	}

	for _, message := range prompt.UserMessages {
		for word := range strings.FieldsFuncSeq(message, separatesURLs) {
			if comparableURL(word) == url {
				return true
			}
		}
	}

	return false
}

func separatesURLs(char rune) bool {
	return unicode.IsSpace(char) || strings.ContainsRune("<>\"|`", char)
}

// comparableURL leaves out the scheme, which users often don't write, and the punctuation around a URL in a sentence.
func comparableURL(word string) string {
	word = strings.ToLower(word)
	if _, rest, found := strings.Cut(word, "://"); found {
		word = rest
	}

	return strings.Trim(word, "/.,;:!?*_'()[]{}")
}

// problemWith is the first message of the rules, or empty for a valid input.
func problemWith[T any](ctx context.Context, input *T, fields ...validation.FieldRules) (string, error) {
	problems, err := validation.Validate(ctx, input, fields...)
	if err != nil {
		return "", err
	}

	for _, messages := range problems.All() {
		return messages[0], nil
	}

	return "", nil
}

type playStationInput struct {
	Name string `json:"name" description:"The name (or partial name) of the radio station to play"`
}

func (prompt *Prompt) playRadioStation(ctx context.Context, input playStationInput) (string, error) {
	station, err := first(repositories.SearchRadioStations(ctx, prompt.Viewer, input.Name, 1))
	if err != nil {
		return "", err
	}

	if station == nil {
		return fmt.Sprintf(`No radio station matching "%s" found.`, input.Name), nil
	}
	prompt.Action = actions.PlayRadioStation{Station: *station}

	return fmt.Sprintf(`Now streaming "%s".`, station.Name), nil
}

type podcastURLInput struct {
	URL string `json:"url" description:"The podcast's RSS feed URL or Apple Podcasts link"`
}

func (prompt *Prompt) subscribeToPodcast(ctx context.Context, input podcastURLInput) (string, error) {
	refusal, err := prompt.refuseFeed(ctx, policies.CreatePodcast(), "You don't have permission to subscribe to podcasts.")
	if refusal != "" || err != nil {
		return refusal, err
	}

	if !prompt.userWrote(input.URL) {
		return "Cannot subscribe to the podcast: " + urlMustBeUsers, nil
	}

	problem, err := problemWith(ctx, &input, rule.Field(&input.URL, rule.Bail, rule.Required, rule.URL, remoteurls.Public))
	if err != nil {
		return "", err
	}

	if problem != "" {
		return "Cannot subscribe to the podcast: " + problem, nil
	}

	podcast, _, err := podcasts.Add(ctx, input.URL, prompt.Viewer.User)
	switch {
	case errors.Is(err, podcasts.ErrAlreadySubscribed):
		return "The user is already subscribed to this podcast.", nil
	case errors.Is(err, podcasts.ErrAppleFeedNotFound):
		return "Could not find this podcast's feed on Apple Podcasts.", nil
	case err != nil:
		if _, ok := errors.AsType[*podcasts.FeedError](err); ok {
			return "Could not read a podcast feed at this URL.", nil
		}

		return "", err
	}

	subscription, err := repositories.GetPodcastSubscription(ctx, prompt.Viewer, podcast.ID)
	if err != nil {
		return "", err
	}
	prompt.Action = actions.AddPodcast{Subscription: subscription}

	return fmt.Sprintf(`Subscribed to the podcast "%s".`, podcast.Title), nil
}

type podcastInput struct {
	Podcast string `json:"podcast" description:"The name of the podcast"`
}

func (prompt *Prompt) playLatestEpisode(ctx context.Context, input podcastInput) (string, error) {
	subscription, err := first(repositories.SearchPodcasts(ctx, prompt.Viewer, input.Podcast, 1))
	if err != nil {
		return "", err
	}

	if subscription == nil {
		return notSubscribedTo(input.Podcast), nil
	}

	podcast := subscription.Podcast
	episode, err := first(repositories.GetEpisodesOfPodcast(ctx, prompt.Viewer, podcast.ID))
	if err != nil {
		return "", err
	}

	if episode == nil {
		return fmt.Sprintf(`The podcast "%s" has no episodes.`, podcast.Title), nil
	}
	prompt.Action = actions.PlayEpisode{Episode: *episode}

	return fmt.Sprintf(`Playing "%s" from "%s".`, episode.Title(), podcast.Title), nil
}

func notSubscribedTo(podcast string) string {
	return fmt.Sprintf(`The user is not subscribed to a podcast matching "%s".`, podcast)
}

// resumePodcast starts an episode that the user finished from the beginning.
func (prompt *Prompt) resumePodcast(ctx context.Context, input podcastInput) (string, error) {
	subscription, err := first(repositories.SearchPodcasts(ctx, prompt.Viewer, input.Podcast, 1))
	if err != nil {
		return "", err
	}

	if subscription == nil {
		return notSubscribedTo(input.Podcast), nil
	}

	title := subscription.Podcast.Title
	state := subscription.PlaybackState()
	if state.CurrentEpisode == nil {
		return notStarted(title), nil
	}

	episode, err := repositories.FindSongForViewer(ctx, prompt.Viewer, *state.CurrentEpisode)
	if err != nil {
		return "", err
	}

	if episode == nil {
		return notStarted(title), nil
	}

	position := int64(state.Progresses[episode.ID])
	if episode.Length > 0 && float64(position) >= episode.Length {
		position = 0
	}
	prompt.Action = actions.PlayEpisode{Episode: *episode, Position: position}

	return fmt.Sprintf(`Continuing "%s" from "%s".`, episode.Title(), title), nil
}

func notStarted(podcast string) string {
	return fmt.Sprintf(`The user has not started any episode of "%s" yet.`, podcast)
}
