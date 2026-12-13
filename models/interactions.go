package models

import (
	"time"

	"app/values"
)

// Favoriteable is what a favorite points at: a *Song, *Album, *Artist, *Podcast or *RadioStation.
type Favoriteable interface{ favoriteable() }

type Favorite struct {
	ID               int64     `json:"id"`
	UserID           int64     `json:"user_id"`
	FavoriteableType string    `json:"favoriteable_type"`
	FavoriteableID   string    `json:"favoriteable_id"`
	Position         int64     `json:"position" db:",default"`
	CreatedAt        time.Time `json:"created_at" db:",default"`

	User         *User        `json:"user,omitzero" model:"belongs_to"`
	Favoriteable Favoriteable `json:"favoriteable,omitzero" model:"morph_to"`
}

// Rateable is what a rating rates: a *Song, *Album, *Artist or *Podcast.
type Rateable interface{ rateable() }

type Rating struct {
	ID           int64      `json:"id"`
	UserID       int64      `json:"user_id"`
	RateableType string     `json:"rateable_type"`
	RateableID   string     `json:"rateable_id"`
	Rating       int64      `json:"rating"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`

	User     *User    `json:"user,omitzero" model:"belongs_to"`
	Rateable Rateable `json:"rateable,omitzero" model:"morph_to"`
}

type Interaction struct {
	ID           int64      `json:"id"`
	UserID       int64      `json:"user_id"`
	SongID       string     `json:"song_id"`
	PlayCount    int64      `json:"play_count" db:",default"`
	LastPlayedAt *time.Time `json:"last_played_at"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
	Song *Song `json:"song,omitzero" model:"belongs_to"`
}

// Play is one play of a song, which listening statistics count.
type Play struct {
	ID       int64     `json:"id"`
	UserID   int64     `json:"user_id"`
	SongID   string    `json:"song_id"`
	PlayedAt time.Time `json:"played_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
	Song *Song `json:"song,omitzero" model:"belongs_to"`
}

// HiddenSong is a song a user hid from their library on Koel Plus.
type HiddenSong struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	SongID    string     `json:"song_id"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
	Song *Song `json:"song,omitzero" model:"belongs_to"`
}

type QueueState struct {
	ID               int64                    `json:"id"`
	UserID           int64                    `json:"user_id"`
	SongIDs          values.Lenient[[]string] `json:"song_ids" db:"song_ids"`
	CurrentSongID    *string                  `json:"current_song_id"`
	PlaybackPosition int64                    `json:"playback_position" db:",default"`
	ChangedBy        *string                  `json:"changed_by"`
	CreatedAt        *time.Time               `json:"created_at"`
	UpdatedAt        *time.Time               `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
