package migrations

import (
	"context"

	"go.laravel.com/db"
)

func useOneCollationForAllTables(ctx context.Context) error {
	conn := db.From(ctx)
	if conn.Dialect() != db.MySQL && conn.Dialect() != db.MariaDB {
		return nil
	}

	for _, table := range []string{
		"cache", "cache_locks", "encyclopedia_cache", "jobs", "job_batches", "job_batch_jobs", "failed_jobs",
		"broadcast_events", "listening_sessions", "listening_session_user", "listening_session_songs",
	} {
		if _, err := conn.Exec(ctx, "alter table `"+table+"` convert to character set utf8mb4 collate utf8mb4_unicode_ci"); err != nil {
			return err
		}
	}

	return nil
}
