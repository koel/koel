package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSongAndGenreIndexToGenreSongTable(ctx context.Context) error {
	return schema.Alter(ctx, "genre_song", func(table *schema.Blueprint) {
		table.Index("song_id", "genre_id")
	})
}
