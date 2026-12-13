package listeners

import (
	"app/events"
	"app/jobs"
)

func QueueDeletionOfUnsubscribedPodcast(event events.PodcastUnsubscribed) jobs.DeleteUnsubscribedPodcast {
	return jobs.DeleteUnsubscribedPodcast{PodcastID: event.PodcastID}
}
