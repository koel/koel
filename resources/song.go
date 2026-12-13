package resources

import (
	"time"
	"uuid"

	"app/models"
)

type SongResource struct {
	Type            string     `json:"type"`
	ID              uuid.UUID  `json:"id"`
	Title           string     `json:"title"`
	Lyrics          string     `json:"lyrics"`
	AlbumID         uuid.UUID  `json:"album_id"`
	AlbumName       string     `json:"album_name"`
	ArtistID        uuid.UUID  `json:"artist_id"`
	ArtistName      string     `json:"artist_name"`
	AlbumArtistID   *uuid.UUID `json:"album_artist_id"`
	AlbumArtistName *string    `json:"album_artist_name"`
	AlbumCover      *string    `json:"album_cover"`
	Length          float64    `json:"length"`
	Track           *int64     `json:"track"`
	Disc            int64      `json:"disc"`
	Year            *int64     `json:"year"`
	MimeType        *string    `json:"mime_type"`
	CreatedAt       time.Time  `json:"created_at"`
}

// Song needs the song's album loaded for the album artist and cover.
func Song(song models.Song) SongResource {
	resource := SongResource{
		Type:       "songs",
		ID:         song.ID,
		Title:      song.Title,
		Lyrics:     song.Lyrics,
		AlbumID:    song.AlbumID,
		AlbumName:  song.AlbumName,
		ArtistID:   song.ArtistID,
		ArtistName: song.ArtistName,
		Length:     song.Length,
		Track:      song.Track,
		Disc:       song.Disc,
		Year:       song.Year,
		MimeType:   song.MimeType,
		CreatedAt:  song.CreatedAt,
	}

	if song.Album != nil {
		resource.AlbumArtistID = &song.Album.ArtistID
		resource.AlbumArtistName = &song.Album.ArtistName
		resource.AlbumCover = song.Album.Cover
	}

	return resource
}
