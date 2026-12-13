package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addOrganizationIDToBroadcastEventsTable(ctx context.Context) error {
	dialect := db.From(ctx).Dialect()

	return schema.Alter(ctx, "broadcast_events", func(table *schema.Blueprint) {
		column := table.String("organization_id").Length(26).Nullable()
		if dialect == db.MySQL || dialect == db.MariaDB {
			column.Collation("utf8mb4_unicode_ci")
		}

		table.Foreign("organization_id").References("organizations", "id").CascadeOnDelete()
	})
}
