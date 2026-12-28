package models

import (
	"context"
	"html"
	"strings"
	"time"

	"go.laravel.com/model"
)

const (
	UnknownArtistName = "Unknown Artist"
	VariousArtistName = "Various Artists"
)

type Artist struct {
	ID          string     `json:"id"`
	StoredName  string     `json:"name" db:"name"`
	Image       *string    `json:"image"`
	UserID      int64      `json:"user_id"`
	MBID        *string    `json:"mbid" db:"mbid"`
	Description *string    `json:"description"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`

	User      *User      `json:"user,omitzero" model:"belongs_to"`
	Albums    []Album    `json:"albums,omitzero" model:"has_many"`
	Songs     []Song     `json:"songs,omitzero" model:"has_many"`
	Favorites []Favorite `json:"favorites,omitzero" model:"morph_many,name=favoriteable"`
	Ratings   []Rating   `json:"ratings,omitzero" model:"morph_many,name=rateable"`
	Tags      []Tag      `json:"tags,omitzero" model:"belongs_to_many"`
}

func (*Artist) favoriteable() {}

func (*Artist) rateable() {}

func (artist *Artist) Creating(context.Context) error {
	ensureULID(&artist.ID)

	return nil
}

// Name decodes the HTML entities tags sometimes arrive with, and names a nameless artist unknown.
func (artist Artist) Name() string {
	name := html.UnescapeString(artist.StoredName)
	if name == "" || name == "0" {
		return UnknownArtistName
	}

	return name
}

func (artist Artist) IsUnknown() bool {
	return artist.Name() == UnknownArtistName
}

// IsStandard reports whether the artist is neither Unknown Artist nor Various Artists.
func (artist Artist) IsStandard() bool {
	return IsStandardArtistName(artist.Name())
}

func IsStandardArtistName(name string) bool {
	return name != UnknownArtistName && name != VariousArtistName
}

// OnlyStandardArtists leaves out Unknown Artist and Various Artists.
func OnlyStandardArtists(artists *model.Builder[Artist]) *model.Builder[Artist] {
	return artists.WhereNotIn("name", []string{UnknownArtistName, VariousArtistName})
}

// NormalizeArtistName names a blank artist unknown, and "VA" Various Artists.
func NormalizeArtistName(name string) string {
	name = strings.TrimSpace(strings.TrimLeft(name, "\uFEFF"))
	switch strings.ToLower(name) {
	case "":
		return UnknownArtistName
	case "various artists", "va":
		return VariousArtistName
	default:
		return name
	}
}

func (artist Artist) BelongsToUser(user User) bool {
	return artist.UserID == user.ID
}

// IsFavorite reports whether the user whose favorites were loaded marked the artist.
func (artist Artist) IsFavorite() bool {
	return len(artist.Favorites) > 0
}

func (artist Artist) Rating() int64 {
	return highestRating(artist.Ratings)
}
