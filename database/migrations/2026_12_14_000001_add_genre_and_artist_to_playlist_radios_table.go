package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addGenreAndArtistToPlaylistRadiosTable(ctx context.Context) error {
	return schema.Alter(ctx, "playlist_radios", func(table *schema.Blueprint) {
		table.ForeignID("genre_id").Nullable()
		table.String("artist_id").Length(26).Nullable()
		table.Integer("owner_id").Unsigned().Nullable()
		table.Unique("owner_id", "genre_id")
		table.Unique("owner_id", "artist_id")
		table.Foreign("genre_id").References("genres", "id").CascadeOnDelete().CascadeOnUpdate()
		table.Foreign("artist_id").References("artists", "id").CascadeOnDelete().CascadeOnUpdate()
		table.Foreign("owner_id").References("users", "id").CascadeOnDelete().CascadeOnUpdate()
	})
}
