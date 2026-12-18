package uploads

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/queue"

	"app/models"
	"app/support"
)

// DispatchJob puts an upload job on the queue the uploader's upload jobs go on.
func DispatchJob(ctx context.Context, job any, uploader models.User) error {
	name, err := jobQueue(ctx, uploader)
	if err != nil {
		return err
	}

	_, err = queue.OnQueue(name).Dispatch(ctx, job)

	return err
}

func jobQueue(ctx context.Context, uploader models.User) (string, error) {
	var name string
	for _, choice := range *laravel.ServicesOf[*support.NamedList[JobQueueChoice]](ctx) {
		var err error
		if name, err = choice.Value(ctx, name, uploader); err != nil {
			return "", err
		}
	}

	return name, nil
}

// JobQueueChoice changes the queue the uploader's upload jobs go on. The queue starts empty: the connection's default.
type JobQueueChoice func(ctx context.Context, queue string, uploader models.User) (string, error)

// JobQueueChoices are none of Koel's own, so upload jobs go on the default queue.
func JobQueueChoices() support.NamedList[JobQueueChoice] {
	return support.NamedList[JobQueueChoice]{}
}
