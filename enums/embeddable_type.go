package enums

// EmbeddableType is what an embed plays.
type EmbeddableType string

const (
	EmbedPlayable  EmbeddableType = "playable"
	EmbedPlaylist  EmbeddableType = "playlist"
	EmbedAlbum     EmbeddableType = "album"
	EmbedArtist    EmbeddableType = "artist"
	EmbedFavorites EmbeddableType = "favorites"
)

type EmbedLayout string

const (
	FullEmbed    EmbedLayout = "full"
	CompactEmbed EmbedLayout = "compact"
)
