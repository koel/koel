// Package actions says what the browser does after the assistant's reply.
package actions

import (
	"app/enums"
	"app/models"
	"app/repositories"
)

type Action interface {
	// Name is what the browser knows the action by.
	Name() string
}

type PlaySongs struct {
	Songs []models.Song
	Queue bool
}

// SuggestSongs comes with the songs as a Markdown list.
type SuggestSongs struct {
	Songs []models.Song
	List  string
}

// PlayEpisode starts at the position, in seconds.
type PlayEpisode struct {
	Episode  models.Song
	Position int64
}

type PlayRadioStation struct{ Station models.RadioStation }

type AddRadioStation struct{ Station models.RadioStation }

type AddPodcast struct{ Subscription models.PodcastSubscription }

type AddToFavorites struct{ Items Favoriteables }

type RemoveFromFavorites struct{ Items Favoriteables }

type AddToPlaylist struct {
	Songs    []models.Song
	Playlist models.Playlist
}

type RemoveFromPlaylist struct {
	Songs    []models.Song
	Playlist models.Playlist
}

type CreateSmartPlaylist struct{ Playlist models.Playlist }

type UpdateAlbum struct{ Album models.Album }

type UpdateArtist struct{ Artist repositories.ArtistWithCover }

type ShowLyrics struct{ Lyrics string }

type UpdateLyrics struct{ Song models.Song }

func (PlaySongs) Name() string           { return "play_songs" }
func (SuggestSongs) Name() string        { return "suggest_songs" }
func (PlayEpisode) Name() string         { return "play_episode" }
func (PlayRadioStation) Name() string    { return "play_radio_station" }
func (AddRadioStation) Name() string     { return "add_radio_station" }
func (AddPodcast) Name() string          { return "add_podcast" }
func (AddToFavorites) Name() string      { return "add_to_favorites" }
func (RemoveFromFavorites) Name() string { return "remove_from_favorites" }
func (AddToPlaylist) Name() string       { return "add_to_playlist" }
func (RemoveFromPlaylist) Name() string  { return "remove_from_playlist" }
func (CreateSmartPlaylist) Name() string { return "create_smart_playlist" }
func (UpdateAlbum) Name() string         { return "update_album" }
func (UpdateArtist) Name() string        { return "update_artist" }
func (ShowLyrics) Name() string          { return "show_lyrics" }
func (UpdateLyrics) Name() string        { return "update_lyrics" }

// Favoriteables are items of one type, in the field of that type.
type Favoriteables struct {
	Type     enums.FavoriteableType
	Songs    []models.Song
	Albums   []models.Album
	Artists  []repositories.ArtistWithCover
	Podcasts []models.PodcastSubscription
	Stations []models.RadioStation
}

func (favoriteables Favoriteables) IDsAndNames() (ids, names []string) {
	add := func(id, name string) {
		ids = append(ids, id)
		names = append(names, name)
	}

	for _, song := range favoriteables.Songs {
		add(song.ID, song.Title())
	}
	for _, album := range favoriteables.Albums {
		add(album.ID, album.Name())
	}
	for _, artist := range favoriteables.Artists {
		add(artist.ID, artist.Name())
	}
	for _, subscription := range favoriteables.Podcasts {
		add(subscription.PodcastID, subscription.Podcast.Title)
	}
	for _, station := range favoriteables.Stations {
		add(station.ID, station.Name)
	}

	return ids, names
}
