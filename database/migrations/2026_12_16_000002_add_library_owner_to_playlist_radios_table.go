package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addLibraryOwnerToPlaylistRadiosTable(ctx context.Context) error {
	return schema.Alter(ctx, "playlist_radios", func(table *schema.Blueprint) {
		table.Integer("library_owner_id").Unsigned().Nullable().Unique()
		table.Foreign("library_owner_id").References("users", "id").CascadeOnDelete().CascadeOnUpdate()
	})
}
