package models

import (
	"context"
	"time"
)

// Tag is a user's own label for songs, albums and artists.
type Tag struct {
	ID        string     `json:"id"`
	UserID    int64      `json:"user_id"`
	Name      string     `json:"name"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`

	User    *User    `json:"user,omitzero" model:"belongs_to"`
	Songs   []Song   `json:"songs,omitzero" model:"belongs_to_many"`
	Albums  []Album  `json:"albums,omitzero" model:"belongs_to_many"`
	Artists []Artist `json:"artists,omitzero" model:"belongs_to_many"`

	SongsCount   *int64 `json:"-" model:"count"`
	AlbumsCount  *int64 `json:"-" model:"count"`
	ArtistsCount *int64 `json:"-" model:"count"`
}

func (tag *Tag) Creating(context.Context) error {
	ensureULID(&tag.ID)

	return nil
}

func (tag Tag) OwnedBy(user User) bool {
	return tag.UserID == user.ID
}

// ItemCount is how many songs, albums and artists carry the tag, or nil when they weren't counted.
func (tag Tag) ItemCount() *int64 {
	if tag.SongsCount == nil || tag.AlbumsCount == nil || tag.ArtistsCount == nil {
		return nil
	}

	return new(*tag.SongsCount + *tag.AlbumsCount + *tag.ArtistsCount)
}
