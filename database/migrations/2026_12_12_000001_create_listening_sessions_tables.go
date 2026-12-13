package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createListeningSessionsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "listening_sessions", func(table *schema.Blueprint) {
		table.ID()
		table.String("token").Unique()
		table.Integer("host_id").Unsigned()
		table.String("current_song_id").Nullable()
		table.Double("anchor_position").Default(0)
		table.BigInteger("anchored_at_ms")
		table.Boolean("is_playing").Default(false)
		table.BigInteger("version").Default(0)
		table.Timestamp("active_at")
		table.Timestamps()
		table.Foreign("host_id").References("users", "id").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "listening_session_user", func(table *schema.Blueprint) {
		table.ForeignID("listening_session_id").Constrained().CascadeOnDelete()
		table.Integer("user_id").Unsigned()
		table.Unique("listening_session_id", "user_id")
		table.Foreign("user_id").References("users", "id").CascadeOnDelete()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "listening_session_songs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("listening_session_id").Constrained().CascadeOnDelete()
		table.String("song_id")
		table.Integer("position")
		table.Index("listening_session_id", "position")
	})
}
