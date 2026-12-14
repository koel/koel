package resources

import (
	"context"
	"path/filepath"

	"app/models"
	"app/repositories"
)

// SongUploadResource is the song an upload became, with its album. UploadKey names the upload of a file that went
// straight to cloud storage.
type SongUploadResource struct {
	Song      SongResource  `json:"song"`
	Album     AlbumResource `json:"album"`
	UploadKey *string       `json:"upload_key"`
}

func SongUpload(ctx context.Context, song models.Song, view View) (SongUploadResource, error) {
	song, err := repositories.GetSongForViewer(ctx, view.Viewer, song.ID)
	if err != nil {
		return SongUploadResource{}, err
	}

	album, err := repositories.GetAlbumForViewer(ctx, view.Viewer, *song.AlbumID)
	if err != nil {
		return SongUploadResource{}, err
	}

	resource, err := Album(album, view)

	return SongUploadResource{Song: Song(song, view), Album: resource}, err
}

type DuplicateUploadResource struct {
	Type       string  `json:"type"`
	ID         string  `json:"id"`
	SongTitle  *string `json:"song_title"`
	ArtistName *string `json:"artist_name"`
	FileName   string  `json:"filename"`
	CreatedAt  *string `json:"created_at"`
}

// DuplicateUpload needs the upload's existing song loaded.
func DuplicateUpload(upload models.DuplicateUpload) DuplicateUploadResource {
	resource := DuplicateUploadResource{
		Type:      "duplicate-uploads",
		ID:        upload.ID,
		FileName:  filepath.Base(upload.Location),
		CreatedAt: formatDate(upload.CreatedAt),
	}

	if song := upload.ExistingSong; song != nil {
		resource.SongTitle = new(song.Title())
		resource.ArtistName = song.ArtistName
	}

	if upload.FileName != nil {
		resource.FileName = *upload.FileName
	}

	return resource
}

func DuplicateUploads(uploads []models.DuplicateUpload) []DuplicateUploadResource {
	return mapTo(uploads, DuplicateUpload)
}
