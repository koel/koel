package models

import (
	"context"
	"html"
	"time"

	"go.laravel.com/db"
)

const UnknownAlbumName = "Unknown Album"

type Album struct {
	ID          string     `json:"id"`
	StoredName  string     `json:"name" db:"name"`
	Cover       *string    `json:"cover" db:",default"`
	SmallCover  *string    `json:"small_cover"`
	ArtistID    string     `json:"artist_id"`
	ArtistName  *string    `json:"artist_name"`
	Year        *int64     `json:"year"`
	UserID      int64      `json:"user_id"`
	MBID        *string    `json:"mbid" db:"mbid"`
	Description *string    `json:"description"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`

	Artist    *Artist    `json:"artist,omitzero" model:"belongs_to"`
	User      *User      `json:"user,omitzero" model:"belongs_to"`
	Songs     []Song     `json:"songs,omitzero" model:"has_many"`
	Favorites []Favorite `json:"favorites,omitzero" model:"morph_many,name=favoriteable"`
	Ratings   []Rating   `json:"ratings,omitzero" model:"morph_many,name=rateable"`
	Tags      []Tag      `json:"tags,omitzero" model:"belongs_to_many"`

	SongsLength *float64 `json:"-" model:"sum=songs.length"`
}

func (*Album) favoriteable() {}

func (*Album) rateable() {}

func (album *Album) Creating(context.Context) error {
	ensureULID(&album.ID)

	return nil
}

// Updating drops the small cover along with a replaced cover, unless a new one comes with it.
func (album *Album) Updating(_ context.Context, changes db.Values) error {
	cover, changesCover := changes["cover"]
	_, changesSmallCover := changes["small_cover"]
	if changesCover && !changesSmallCover && !sameText(cover, album.Cover) {
		changes["small_cover"] = nil
	}

	return nil
}

func sameText(value any, current *string) bool {
	switch value := value.(type) {
	case string:
		return current != nil && *current == value
	case *string:
		return value == current || value != nil && current != nil && *value == *current
	default:
		return value == nil && current == nil
	}
}

// Name decodes the HTML entities tags sometimes arrive with.
func (album Album) Name() string {
	return html.UnescapeString(album.StoredName)
}

// IsStandard reports whether the album is any album but the Unknown Album.
func (album Album) IsStandard() bool {
	return album.StoredName != UnknownAlbumName
}

// IsIdentifiable reports whether both the album and its artist are known, so online sources can look it up. It
// needs the artist loaded.
func (album Album) IsIdentifiable() bool {
	return album.IsStandard() && album.Artist != nil && !album.Artist.IsUnknown()
}

func (album Album) BelongsToUser(user User) bool {
	return album.UserID == user.ID
}

// IsFavorite reports whether the user whose favorites were loaded marked the album.
func (album Album) IsFavorite() bool {
	return len(album.Favorites) > 0
}

func (album Album) Rating() int64 {
	return highestRating(album.Ratings)
}

// Length is the total length of the songs. It needs SongsLength loaded.
func (album Album) Length() float64 {
	if album.SongsLength == nil {
		return 0
	}

	return *album.SongsLength
}
