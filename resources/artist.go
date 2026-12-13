package resources

import (
	"app/policies"
	"app/repositories"
)

type ArtistResource struct {
	Type        string  `json:"type"`
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Image       *string `json:"image"`
	AlbumCover  *string `json:"album_cover"`
	Description *string `json:"description"`
	CreatedAt   *string `json:"created_at"`

	*MusicBrainzAttributes

	IsExternal  bool           `json:"is_external"`
	Favorite    bool           `json:"favorite"`
	Rating      int64          `json:"rating"`
	Permissions EditPermission `json:"permissions"`
}

func Artist(artist repositories.ArtistWithCover, view View) (ArtistResource, error) {
	resources, err := Artists([]repositories.ArtistWithCover{artist}, view)
	if err != nil {
		return ArtistResource{}, err
	}

	return resources[0], nil
}

// Artists needs artists a repository loaded for the viewer.
func Artists(artists []repositories.ArtistWithCover, view View) ([]ArtistResource, error) {
	managesSongs, err := view.managesSongs()
	if err != nil {
		return nil, err
	}

	return mapTo(artists, func(artist repositories.ArtistWithCover) ArtistResource {
		return ArtistResource{
			Type:                  "artists",
			ID:                    artist.ID,
			Name:                  artist.Name(),
			Image:                 view.imageURL(artist.Image),
			AlbumCover:            view.imageURL(artist.AlbumCover),
			Description:           artist.Description,
			CreatedAt:             formatDate(artist.CreatedAt),
			MusicBrainzAttributes: view.musicBrainzAttributes(artist.MBID),
			IsExternal:            view.Viewer.IsPlus && !artist.BelongsToUser(view.Viewer.User),
			Favorite:              artist.IsFavorite(),
			Rating:                artist.Rating(),
			Permissions: EditPermission{
				Edit: policies.CanUpdateArtist(view.Viewer.User, artist.Artist, view.Viewer.IsPlus, managesSongs),
			},
		}
	}), nil
}
