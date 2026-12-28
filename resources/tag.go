package resources

import (
	"app/models"
	"app/repositories"
)

type TagResource struct {
	Type      string   `json:"type"`
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	SongCount *int     `json:"song_count,omitzero"`
	Length    *float64 `json:"length,omitzero"`
	ItemCount *int64   `json:"item_count,omitzero"`
}

func Tag(tag models.Tag) TagResource {
	return TagResource{Type: "tags", ID: tag.ID, Name: tag.Name, ItemCount: tag.ItemCount()}
}

func Tags(tags []models.Tag) []TagResource {
	return mapTo(tags, Tag)
}

// TagWithSongsSummary is the tag with how many of the viewer's songs carry it and how long they last.
func TagWithSongsSummary(tag models.Tag, summary repositories.TaggedSongsSummary) TagResource {
	resource := Tag(tag)
	resource.SongCount, resource.Length = &summary.SongCount, &summary.Length

	return resource
}
