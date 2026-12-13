package events

import "app/models"

// SongFavoritesChanged says the user marked or unmarked songs as favorites.
type SongFavoritesChanged struct {
	User         models.User
	SongIDs      []string
	AreFavorites bool
}

// PlaybackStarted says the user started to play a song or an episode.
type PlaybackStarted struct {
	User models.User
	Song models.Song
}
