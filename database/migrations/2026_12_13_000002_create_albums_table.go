package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAlbumsTable(ctx context.Context) error {
	return schema.Create(ctx, "albums", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("artist_id").Constrained().CascadeOnDelete()
		table.String("artist_name")
		table.String("name")
		table.String("cover").Nullable()
		table.Integer("year").Nullable()
		table.Timestamps()

		table.Unique("artist_id", "name")
	})
}
