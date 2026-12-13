package models

import (
	"time"
	"uuid"
)

type Artist struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Image     *string   `json:"image"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Albums []Album `json:"albums,omitzero" model:"has_many"`
	Songs  []Song  `json:"songs,omitzero" model:"has_many"`
}
