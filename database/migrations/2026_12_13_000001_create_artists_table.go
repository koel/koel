package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createArtistsTable(ctx context.Context) error {
	return schema.Create(ctx, "artists", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name").Unique()
		table.String("image").Nullable()
		table.Timestamps()
	})
}
