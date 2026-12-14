package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// AddMissingID completes the migrations table that an old Laravel created, since the framework sorts by id.
// A database that can't be read is left for the command to report.
func AddMissingID(ctx context.Context) error {
	isInstalled, err := schema.HasTable(ctx, "migrations")
	if err != nil || !isInstalled {
		return nil
	}

	hasID, err := schema.HasColumn(ctx, "migrations", "id")
	if err != nil || hasID {
		return err
	}

	return schema.Alter(ctx, "migrations", func(table *schema.Blueprint) { table.Increments("id").First() })
}
