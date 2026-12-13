package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/models"
	"app/services/users"
)

type DeleteUser struct {
	User models.User `queue:"model"`
}

func (DeleteUser) JobOptions() queue.Options {
	return queue.Options{Timeout: 24 * time.Hour, Tries: 3, Backoff: []time.Duration{time.Minute}}
}

func (job DeleteUser) Handle(ctx context.Context) error {
	return users.Delete(ctx, job.User)
}
