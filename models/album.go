package models

import (
	"time"
	"uuid"
)

type Album struct {
	ID         uuid.UUID `json:"id"`
	ArtistID   uuid.UUID `json:"artist_id"`
	ArtistName string    `json:"artist_name"`
	Name       string    `json:"name"`
	Cover      *string   `json:"cover"`
	Year       *int64    `json:"year"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Artist *Artist `json:"artist,omitzero" model:"belongs_to"`
	Songs  []Song  `json:"songs,omitzero" model:"has_many"`
}
