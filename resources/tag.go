package resources

import "app/models"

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
