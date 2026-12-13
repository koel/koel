package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlaylistRadiosTable(ctx context.Context) error {
	return schema.Create(ctx, "playlist_radios", func(table *schema.Blueprint) {
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")
		table.ID()
		table.String("playlist_id").Length(36).Nullable().Unique()
		table.Integer("user_id").Unsigned().Nullable().Unique()
		table.String("token").Length(36).Unique()
		table.Timestamp("started_at")
		table.Timestamps()
		table.Foreign("playlist_id").References("playlists", "id").CascadeOnDelete().CascadeOnUpdate()
		table.Foreign("user_id").References("users", "id").CascadeOnDelete().CascadeOnUpdate()
	})
}
