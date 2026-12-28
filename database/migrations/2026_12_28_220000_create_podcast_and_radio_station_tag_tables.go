package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPodcastAndRadioStationTagTables(ctx context.Context) error {
	for _, taggable := range []struct {
		name, table string
		keyLength   int
	}{
		{"podcast", "podcasts", 36},
		{"radio_station", "radio_stations", 26},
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
