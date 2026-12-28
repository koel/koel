package enums

// TaggableType is what a tag can be on, by its morph name.
type TaggableType string

const (
	TaggablePlayable TaggableType = "playable"
	TaggableAlbum    TaggableType = "album"
	TaggableArtist   TaggableType = "artist"
)

// Relation is the tag's relation that holds items of the type.
func (taggableType TaggableType) Relation() string {
	switch taggableType {
	case TaggableAlbum:
		return "albums"
	case TaggableArtist:
		return "artists"
	default:
		return "songs"
	}
}
