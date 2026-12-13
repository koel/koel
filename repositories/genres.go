package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
	"app/values"
)

const genreTotals = "COUNT(songs.id) AS song_count, COALESCE(SUM(songs.length), 0) AS length"

// FindGenreByRouteKey finds the genre by its public ID, or gives nil for "no-genre", which names the songs without
// a genre.
func FindGenreByRouteKey(ctx context.Context, key string) (*models.Genre, error) {
	if key == models.NoGenrePublicID {
		return nil, nil
	}

	genre, err := orModelNotFound(model.Query[models.Genre]().WhereEq("public_id", key).First(ctx))
	if err != nil {
		return nil, err
	}

	return &genre, nil
}

// GetGenreSummaries is the genres of the viewer's songs by name, after the songs without a genre if there are any.
func GetGenreSummaries(ctx context.Context, viewer Viewer) ([]values.GenreSummary, error) {
	summaries, err := viewer.songs().
		Join("genre_song", "genre_song.song_id", "=", "id").
		Join("genres", "genres.id", "=", "genre_song.genre_id").
		GroupBy("genres.id", "genres.name", "genres.public_id").
		OrderBy("genres.name").
		Select("genres.public_id", "genres.name").
		SelectRaw(genreTotals).
		Get[values.GenreSummary](ctx)
	if err != nil {
		return nil, err
	}

	genreless, err := GetGenreSummary(ctx, viewer, nil)
	if genreless.SongCount > 0 {
		summaries = append([]values.GenreSummary{genreless}, summaries...)
	}

	return summaries, err
}

// GetGenreSummary sums up the viewer's songs in the genre, or the ones without a genre when it is nil.
func GetGenreSummary(ctx context.Context, viewer Viewer, genre *models.Genre) (values.GenreSummary, error) {
	summary, err := viewer.songs().Scope(inGenre(genre)).Select().SelectRaw(genreTotals).First[values.GenreSummary](ctx)
	if err != nil {
		return values.GenreSummary{}, err
	}

	summary.PublicID, summary.Name = models.NoGenrePublicID, models.NoGenreName
	if genre != nil {
		summary.PublicID, summary.Name = genre.PublicID, genre.Name
	}

	return summary, nil
}
