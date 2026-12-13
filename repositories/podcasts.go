package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// GetPodcastSubscription is the viewer's subscription to the podcast, with the podcast as the viewer sees it.
func GetPodcastSubscription(ctx context.Context, viewer Viewer, podcastID string) (models.PodcastSubscription, error) {
	return viewer.subscriptionsWithDetails().WhereEq("podcast_id", podcastID).First(ctx)
}

func (viewer Viewer) subscriptionsWithDetails() *model.Builder[models.PodcastSubscription] {
	return model.Query[models.PodcastSubscription]().
		Scope(ofUser[models.PodcastSubscription](viewer.User)).
		With("podcast").
		WithQuery("podcast.favorites", ofUser[models.Favorite](viewer.User)).
		WithQuery("podcast.ratings", ofUser[models.Rating](viewer.User))
}

func FindPodcastSubscription(ctx context.Context, user models.User, podcastID string) (*models.PodcastSubscription, error) {
	return optional(model.Query[models.PodcastSubscription]().
		WhereEq("user_id", user.ID).
		WhereEq("podcast_id", podcastID).
		First(ctx))
}

func CountPodcastSubscriptionsOfViewer(ctx context.Context, viewer Viewer) (int, error) {
	return model.Query[models.PodcastSubscription]().WhereEq("user_id", viewer.ID).Count(ctx)
}

func CountEpisodesOfViewer(ctx context.Context, viewer Viewer) (int, error) {
	return model.Query[models.Song]().WhereExists(subscriptionToPodcastOfSong(viewer.User)).Count(ctx)
}
