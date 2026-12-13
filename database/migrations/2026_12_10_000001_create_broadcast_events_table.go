package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBroadcastEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "broadcast_events", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Nullable()
		table.String("name")
		table.LongText("payload")
		table.String("sender").Nullable()
		table.Timestamp("created_at")
		table.Index("created_at")
	})
}
