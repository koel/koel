package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSongsTable(ctx context.Context) error {
	return schema.Create(ctx, "songs", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("album_id").Constrained().CascadeOnDelete()
		table.String("album_name")
		table.ForeignUUID("artist_id").Constrained().CascadeOnDelete()
		table.String("artist_name")
		table.String("title")
		table.Float("length")
		table.Integer("track").Nullable()
		table.Integer("disc").Default(1)
		table.Integer("year").Nullable()
		table.Text("lyrics")
		table.Text("path").Unique()
		table.BigInteger("mtime")
		table.String("mime_type").Nullable()
		table.BigInteger("file_size")
		table.Timestamps()

		table.Index("track", "disc")
	})
}
