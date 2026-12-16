package resources

import (
	"app/models"
	"app/support"
	"app/values"
)

type PodcastResource struct {
	Type         string                          `json:"type"`
	ID           string                          `json:"id"`
	URL          string                          `json:"url"`
	Title        string                          `json:"title"`
	Image        string                          `json:"image"`
	Link         string                          `json:"link"`
	Description  string                          `json:"description"`
	Author       *string                         `json:"author"`
	Favorite     bool                            `json:"favorite"`
	Rating       int64                           `json:"rating"`
	SubscribedAt *string                         `json:"subscribed_at"`
	LastPlayedAt *string                         `json:"last_played_at"`
	State        values.PodcastSubscriptionState `json:"state"`
}

// Podcast needs a subscription a repository loaded for the viewer.
func Podcast(subscription models.PodcastSubscription) PodcastResource {
	podcast := subscription.Podcast

	return PodcastResource{
		Type:         "podcasts",
		ID:           podcast.ID,
		URL:          podcast.URL,
		Title:        podcast.Title,
		Image:        podcast.Image,
		Link:         support.WebLinkOrEmpty(podcast.Link),
		Description:  podcast.Description,
		Author:       podcast.Author,
		Favorite:     podcast.IsFavorite(),
		Rating:       podcast.Rating(),
		SubscribedAt: formatDate(subscription.CreatedAt),
		LastPlayedAt: formatDate(subscription.UpdatedAt),
		State:        subscription.PlaybackState(),
	}
}

func Podcasts(subscriptions []models.PodcastSubscription) []PodcastResource {
	return mapTo(subscriptions, Podcast)
}
