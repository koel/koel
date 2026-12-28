package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTagsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "tags", func(table *schema.Blueprint) {
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")
		table.String("id").Length(26).Primary()
		table.Integer("user_id").Unsigned()
		table.String("name")
		table.Timestamps()
		table.Unique("user_id", "name")
		table.Foreign("user_id").References("users", "id").CascadeOnUpdate().CascadeOnDelete()
	}); err != nil {
		return err
	}

	for _, taggable := range []struct {
		name, table string
		keyLength   int
	}{
		{"song", "songs", 36},
		{"album", "albums", 26},
		{"artist", "artists", 26},
	} {
		column := taggable.name + "_id"
		if err := schema.Create(ctx, taggable.name+"_tag", func(table *schema.Blueprint) {
			table.Charset("utf8mb4")
			table.Collation("utf8mb4_unicode_ci")
			table.String("tag_id").Length(26)
			table.String(column).Length(taggable.keyLength)
			table.Primary("tag_id", column)
			table.Index(column)
			table.Foreign("tag_id").References("tags", "id").CascadeOnUpdate().CascadeOnDelete()
			table.Foreign(column).References(taggable.table, "id").CascadeOnUpdate().CascadeOnDelete()
		}); err != nil {
			return err
		}
	}

	return nil
}
