package resources

import "app/values"

type GenreResource struct {
	Type      string  `json:"type"`
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	SongCount int     `json:"song_count"`
	Length    float64 `json:"length"`
}

func Genre(summary values.GenreSummary) GenreResource {
	return GenreResource{
		Type:      "genres",
		ID:        summary.PublicID,
		Name:      summary.Name,
		SongCount: summary.SongCount,
		Length:    summary.Length,
	}
}

func Genres(summaries []values.GenreSummary) []GenreResource {
	return mapTo(summaries, Genre)
}
