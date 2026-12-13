package values

// GenreSummary is a genre with how many of a user's songs it has, and how long they last.
type GenreSummary struct {
	PublicID  string  `json:"public_id"`
	Name      string  `json:"name"`
	SongCount int     `json:"song_count"`
	Length    float64 `json:"length"`
}
