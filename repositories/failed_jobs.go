package repositories

import (
	"context"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
)

func CountFailedJobsSince(ctx context.Context, failed config.FailedJobs, failedSince time.Time) (int, error) {
	if failed.Connection != "" {
		ctx = db.Connection(ctx, failed.Connection)
	}

	return db.Table(failed.Table).WhereGe("failed_at", failedSince).Count(ctx)
}
