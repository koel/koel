package values

// ListeningSummary sums up a user's plays within some time. ListeningTime is in seconds.
type ListeningSummary struct {
	Plays         int64   `json:"plays"`
	ListeningTime float64 `json:"listening_time"`
	SongCount     int64   `json:"song_count"`
	ArtistCount   int64   `json:"artist_count"`
}

// GenreListeningTime names the genre by its public ID.
type GenreListeningTime struct {
	ID            string  `json:"id" db:"public_id"`
	Name          string  `json:"name"`
	ListeningTime float64 `json:"listening_time"`
}

// HourListening is what a user played within one hour of UTC.
type HourListening struct {
	Hour          string  `json:"hour"`
	Plays         int64   `json:"plays"`
	ListeningTime float64 `json:"listening_time"`
}

// Discoveries counts what a user played for the first time.
type Discoveries struct {
	SongCount   int `json:"song_count"`
	ArtistCount int `json:"artist_count"`
}

// ListeningStreak counts the days in a row with at least one play.
type ListeningStreak struct {
	CurrentDays int `json:"current_days"`
	LongestDays int `json:"longest_days"`
}

// RankedPlays is how often a user played the song.
type RankedPlays struct {
	SongID string `json:"song_id"`
	Plays  int64  `json:"plays"`
}

// RankedListeningTime is how many seconds a user listened to the artist or album.
type RankedListeningTime struct {
	ID            string  `json:"id" db:"ranked_id"`
	ListeningTime float64 `json:"listening_time"`
}

// LibraryStatistic is a figure on the user's library page.
type LibraryStatistic struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value int64  `json:"value"`
	Unit  string `json:"unit"`
	Used  *int64 `json:"used"`
	Limit *int64 `json:"limit"`
}
