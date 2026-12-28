package resources

import (
	"app/models"
	"app/repositories"
)

type TagResource struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	ItemCount *int64 `json:"item_count,omitzero"`
}

func Tag(tag models.Tag) TagResource {
	return TagResource{Type: "tags", ID: tag.ID, Name: tag.Name, ItemCount: tag.ItemCount()}
}

func Tags(tags []models.Tag) []TagResource {
	return mapTo(tags, Tag)
}

type TaggedItemsResource struct {
	Songs   []SongResource   `json:"songs"`
	Albums  []AlbumResource  `json:"albums"`
	Artists []ArtistResource `json:"artists"`
}

func TaggedItems(songs []models.Song, albums []models.Album, artists []repositories.ArtistWithCover, view View) (TaggedItemsResource, error) {
	albumResources, err := Albums(albums, view)
	if err != nil {
		return TaggedItemsResource{}, err
	}

	artistResources, err := Artists(artists, view)

	return TaggedItemsResource{Songs: Songs(songs, view), Albums: albumResources, Artists: artistResources}, err
}
