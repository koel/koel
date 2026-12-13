package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addLimitAndOrderToPlaylistsTable(ctx context.Context) error {
	return schema.Alter(ctx, "playlists", func(table *schema.Blueprint) {
		table.Integer("smart_limit").Unsigned().Nullable()
		table.String("smart_limit_unit").Length(16).Nullable()
		table.String("smart_order").Length(32).Nullable()
	})
}
