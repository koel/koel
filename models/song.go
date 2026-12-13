package models

import (
	"time"
	"uuid"
)

type Song struct {
	ID         uuid.UUID `json:"id"`
	AlbumID    uuid.UUID `json:"album_id"`
	AlbumName  string    `json:"album_name"`
	ArtistID   uuid.UUID `json:"artist_id"`
	ArtistName string    `json:"artist_name"`
	Title      string    `json:"title"`
	Length     float64   `json:"length"`
	Track      *int64    `json:"track"`
	Disc       int64     `json:"disc" db:",default"`
	Year       *int64    `json:"year"`
	Lyrics     string    `json:"lyrics"`
	Path       string    `json:"-"`
	Mtime      int64     `json:"-"`
	MimeType   *string   `json:"mime_type"`
	FileSize   int64     `json:"file_size"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Album  *Album  `json:"album,omitzero" model:"belongs_to"`
	Artist *Artist `json:"artist,omitzero" model:"belongs_to"`
}
