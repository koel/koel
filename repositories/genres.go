package repositories

import (
	"context"
	"strings"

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

	genre, err := GetGenre(ctx, key)
	if err != nil {
		return nil, err
	}

	return &genre, nil
}

// GetGenre finds no genre for "no-genre".
func GetGenre(ctx context.Context, publicID string) (models.Genre, error) {
	return orModelNotFound(model.Query[models.Genre]().WhereEq("public_id", strings.ToLower(publicID)).First(ctx))
}

// FindGenreMatching prefers the genre of exactly that name over the first one whose name contains the text.
func FindGenreMatching(ctx context.Context, text string) (*models.Genre, error) {
	genre, err := FindGenreByName(ctx, text)
	if genre != nil || err != nil {
		return genre, err
	}

	return optional(model.Query[models.Genre]().WhereLike("name", "%"+text+"%", false).OrderBy("name").First(ctx))
}

// CountAlbumsByGenre counts, by the genre's public ID, the albums with songs of the viewer's in it.
func CountAlbumsByGenre(ctx context.Context, viewer Viewer) (map[string]int64, error) {
	found, err := viewerSongs(viewer).
		Join("genre_song", "genre_song.song_id", "=", "id").
		Join("genres", "genres.id", "=", "genre_song.genre_id").
		GroupBy("genres.public_id").
		Select("genres.public_id").
		SelectRaw("COUNT(DISTINCT songs.album_id) AS album_count").
		Get[struct {
		PublicID   string
		AlbumCount int64
	}](ctx)
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64, len(found)+1)
	for _, genre := range found {
		counts[genre.PublicID] = genre.AlbumCount
	}

	genreless, err := viewerSongs(viewer).Scope(inGenre(nil)).CountDistinct(ctx, "album_id")
	counts[models.NoGenrePublicID] = int64(genreless)

	return counts, err
}

// GetGenreSummaries is the genres of the viewer's songs by name, after the songs without a genre if there are any.
func GetGenreSummaries(ctx context.Context, viewer Viewer) ([]values.GenreSummary, error) {
	summaries, err := viewerSongs(viewer).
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
	summary, err := viewerSongs(viewer).Scope(inGenre(genre)).Select().SelectRaw(genreTotals).First[values.GenreSummary](ctx)
	if err != nil {
		return values.GenreSummary{}, err
	}

	summary.PublicID, summary.Name = models.NoGenrePublicID, models.NoGenreName
	if genre != nil {
		summary.PublicID, summary.Name = genre.PublicID, genre.Name
	}

	return summary, nil
}
