package enums

// FavoriteableType is what a favorite can point at, by its morph name.
type FavoriteableType string

const (
	FavoritePlayable     FavoriteableType = "playable"
	FavoriteAlbum        FavoriteableType = "album"
	FavoriteArtist       FavoriteableType = "artist"
	FavoritePodcast      FavoriteableType = "podcast"
	FavoriteRadioStation FavoriteableType = "radio-station"
)
