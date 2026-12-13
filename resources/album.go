package resources

import (
	"app/models"
	"app/policies"
	"cmp"
)

type AlbumResource struct {
	Type       string  `json:"type"`
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	ArtistID   string  `json:"artist_id"`
	ArtistName string  `json:"artist_name"`
	Cover      *string `json:"cover"`
	SmallCover *string `json:"small_cover"`
	CreatedAt  *string `json:"created_at"`

	*MusicBrainzAttributes

	Year        *int64         `json:"year"`
	Description *string        `json:"description"`
	IsExternal  bool           `json:"is_external"`
	Favorite    bool           `json:"favorite"`
	Length      float64        `json:"length"`
	Rating      int64          `json:"rating"`
	Permissions EditPermission `json:"permissions"`
}

func Album(album models.Album, view View) (AlbumResource, error) {
	resources, err := Albums([]models.Album{album}, view)
	if err != nil {
		return AlbumResource{}, err
	}

	return resources[0], nil
}

// Albums needs albums a repository loaded for the viewer.
func Albums(albums []models.Album, view View) ([]AlbumResource, error) {
	managesSongs, err := view.managesSongs()
	if err != nil {
		return nil, err
	}

	return mapTo(albums, func(album models.Album) AlbumResource {
		cover := view.imageURL(album.Cover)

		return AlbumResource{
			Type:                  "albums",
			ID:                    album.ID,
			Name:                  album.Name(),
			ArtistID:              album.ArtistID,
			ArtistName:            album.Artist.Name(),
			Cover:                 cover,
			SmallCover:            cmp.Or(view.imageURL(album.SmallCover), cover),
			CreatedAt:             formatDate(album.CreatedAt),
			MusicBrainzAttributes: view.musicBrainzAttributes(album.MBID),
			Year:                  album.Year,
			Description:           album.Description,
			IsExternal:            view.Viewer.IsPlus && !album.BelongsToUser(view.Viewer.User),
			Favorite:              album.IsFavorite(),
			Length:                album.Length(),
			Rating:                album.Rating(),
			Permissions: EditPermission{
				Edit: policies.CanUpdateAlbum(view.Viewer.User, album, view.Viewer.IsPlus, managesSongs),
			},
		}
	}), nil
}

type AlbumThumbnailResource struct {
	ThumbnailURL *string `json:"thumbnailUrl"`
}

func AlbumThumbnail(fileName string, view View) AlbumThumbnailResource {
	return AlbumThumbnailResource{ThumbnailURL: view.imageURL(&fileName)}
}
