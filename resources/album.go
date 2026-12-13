package resources

import (
	"time"

	"app/models"
)

type AlbumResource struct {
	Type       string         `json:"type"`
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	ArtistID   string         `json:"artist_id"`
	ArtistName *string        `json:"artist_name"`
	Cover      *string        `json:"cover"`
	Year       *int64         `json:"year"`
	CreatedAt  *time.Time     `json:"created_at"`
	Songs      []SongResource `json:"songs,omitzero"`
}

func Album(album models.Album) AlbumResource {
	resource := AlbumResource{
		Type:       "albums",
		ID:         album.ID,
		Name:       album.Name(),
		ArtistID:   album.ArtistID,
		ArtistName: album.ArtistName,
		Cover:      album.Cover,
		Year:       album.Year,
		CreatedAt:  album.CreatedAt,
	}

	for _, song := range album.Songs {
		song.Album = &album
		resource.Songs = append(resource.Songs, Song(song))
	}

	return resource
}
