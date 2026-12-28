package models

import (
	"time"

	"app/values"
)

type Podcast struct {
	ID             string                                   `json:"id" db:",uuid"`
	URL            string                                   `json:"url" db:"url"`
	Link           string                                   `json:"link"`
	Title          string                                   `json:"title"`
	Image          string                                   `json:"image"`
	Author         *string                                  `json:"author"`
	Description    string                                   `json:"description"`
	StoredMetadata values.Lenient[values.PodcastMetadata]   `json:"-" db:"metadata"`
	Categories     values.Lenient[[]values.PodcastCategory] `json:"categories"`
	Explicit       bool                                     `json:"explicit"`
	Language       string                                   `json:"language"`
	AddedBy        *int64                                   `json:"added_by"`
	LastSyncedAt   time.Time                                `json:"last_synced_at"`
	CreatedAt      *time.Time                               `json:"created_at"`
	UpdatedAt      *time.Time                               `json:"updated_at"`

	Favorites []Favorite `json:"favorites,omitzero" model:"morph_many,name=favoriteable"`
	Ratings   []Rating   `json:"ratings,omitzero" model:"morph_many,name=rateable"`
	Tags      []Tag      `json:"tags,omitzero" model:"belongs_to_many"`
}

func (*Podcast) favoriteable() {}

func (*Podcast) rateable() {}

func (podcast Podcast) Metadata() values.PodcastMetadata {
	return podcast.StoredMetadata.V
}

// IsFavorite reports whether the user whose favorites were loaded marked the podcast.
func (podcast Podcast) IsFavorite() bool {
	return len(podcast.Favorites) > 0
}

func (podcast Podcast) Rating() int64 {
	return highestRating(podcast.Ratings)
}

// PodcastSubscription is a user's subscription to a podcast, and where they are in it.
type PodcastSubscription struct {
	ID        int64                                            `json:"id"`
	UserID    int64                                            `json:"user_id"`
	PodcastID string                                           `json:"podcast_id"`
	State     *values.Lenient[values.PodcastSubscriptionState] `json:"-"`
	CreatedAt *time.Time                                       `json:"created_at"`
	UpdatedAt *time.Time                                       `json:"updated_at"`

	User    *User    `json:"user,omitzero" model:"belongs_to"`
	Podcast *Podcast `json:"podcast,omitzero" model:"belongs_to"`
}

func (PodcastSubscription) TableName() string { return "podcast_user" }

func (subscription PodcastSubscription) PlaybackState() values.PodcastSubscriptionState {
	if subscription.State == nil || subscription.State.V.Progresses == nil {
		return values.PodcastSubscriptionState{Progresses: map[string]float64{}}
	}

	return subscription.State.V
}
