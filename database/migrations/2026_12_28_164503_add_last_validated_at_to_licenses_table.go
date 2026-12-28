package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addLastValidatedAtToLicensesTable(ctx context.Context) error {
	return schema.Alter(ctx, "licenses", func(table *schema.Blueprint) {
		table.Timestamp("last_validated_at").Nullable()
	})
}
