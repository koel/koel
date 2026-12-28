package enums

// TaggableType is what a tag can be on, by its morph name.
type TaggableType string

const (
	TaggablePlayable     TaggableType = "playable"
	TaggableAlbum        TaggableType = "album"
	TaggableArtist       TaggableType = "artist"
	TaggablePodcast      TaggableType = "podcast"
	TaggableRadioStation TaggableType = "radio-station"
)

// Relation is the tag's relation that holds items of the type.
func (taggableType TaggableType) Relation() string {
	switch taggableType {
	case TaggableAlbum:
		return "albums"
	case TaggableArtist:
		return "artists"
	case TaggablePodcast:
		return "podcasts"
	case TaggableRadioStation:
		return "radio_stations"
	default:
		return "songs"
	}
}
