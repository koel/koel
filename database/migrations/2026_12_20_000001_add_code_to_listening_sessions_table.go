package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/models"
)

func addCodeToListeningSessionsTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "listening_sessions", func(table *schema.Blueprint) {
		table.String("code").Length(models.ListeningSessionCodeLength).Nullable().Unique()
	}); err != nil {
		return err
	}

	ids, err := db.Table("listening_sessions").Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	for _, id := range ids {
		if _, err := db.Table("listening_sessions").WhereEq("id", id).Update(ctx, db.Values{"code": models.NewListeningSessionCode()}); err != nil {
			return err
		}
	}

	return schema.Alter(ctx, "listening_sessions", func(table *schema.Blueprint) {
		table.String("code").Length(models.ListeningSessionCodeLength).Change()
	})
}
