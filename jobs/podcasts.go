package jobs

import (
	"context"

	"app/services/podcasts"
)

type DeleteUnsubscribedPodcast struct {
	PodcastID string
}

func (job DeleteUnsubscribedPodcast) Handle(ctx context.Context) error {
	return podcasts.DeleteIfUnsubscribed(ctx, job.PodcastID)
}
