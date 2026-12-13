package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func rebuildQueueTables(ctx context.Context) error {
	for _, table := range []string{"job_batch_jobs", "job_batches", "failed_jobs", "jobs"} {
		if err := schema.DropIfExists(ctx, table); err != nil {
			return err
		}
	}

	if err := schema.Create(ctx, "jobs", func(table *schema.Blueprint) {
		table.ID()
		table.String("queue")
		table.LongText("payload")
		table.Integer("attempts").Default(0)
		table.Timestamp("reserved_at").Nullable()
		table.Timestamp("available_at")
		table.Timestamp("created_at")
		table.Index("queue", "id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "failed_jobs", func(table *schema.Blueprint) {
		table.ID()
		table.String("job_id").Length(36).Unique()
		table.String("connection")
		table.String("queue")
		table.LongText("payload")
		table.LongText("error")
		table.Timestamp("failed_at")
		table.Index("connection", "queue", "failed_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "job_batches", func(table *schema.Blueprint) {
		table.String("id").Length(36).Primary()
		table.String("name").Nullable()
		table.Integer("total_jobs")
		table.Integer("pending_jobs")
		table.Integer("failed_jobs")
		table.LongText("options")
		table.Timestamp("created_at")
		table.Timestamp("cancelled_at").Nullable()
		table.Timestamp("finished_at").Nullable()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "job_batch_jobs", func(table *schema.Blueprint) {
		table.String("batch_id").Length(36)
		table.String("job_id").Length(36)
		table.String("status").Length(16)
		table.Primary("batch_id", "job_id")
	})
}
