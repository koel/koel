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

func FindPodcast(ctx context.Context, id string) (models.Podcast, error) {
	return model.Find[models.Podcast](ctx, id)
}

func FindPodcastByURL(ctx context.Context, url string) (*models.Podcast, error) {
	return optional(model.Query[models.Podcast]().WhereEq("url", url).First(ctx))
}

// LockPodcast keeps other transactions from locking the podcast until this one ends. It comes before any other read,
// as LockUser does.
func LockPodcast(ctx context.Context, id string) (models.Podcast, error) {
	return model.Query[models.Podcast]().LockForUpdate().Find(ctx, id)
}

func GetAllPodcasts(ctx context.Context) ([]models.Podcast, error) {
	return model.Query[models.Podcast]().Get(ctx)
}

// GetPodcastSubscriptions is the viewer's subscriptions with the podcasts as the viewer sees them, or only the ones to
// favorite podcasts.
func GetPodcastSubscriptions(ctx context.Context, viewer Viewer, favoritesOnly bool) ([]models.PodcastSubscription, error) {
	subscriptions := viewer.subscriptionsWithDetails()
	if favoritesOnly {
		subscriptions = subscriptions.WhereHas("podcast.favorites", ofUser[models.Favorite](viewer.User))
	}

	return subscriptions.OrderBy("id").Get(ctx)
}

func GetRecentPodcastSubscriptions(ctx context.Context, viewer Viewer, limit int) ([]models.PodcastSubscription, error) {
	return viewer.subscriptionsWithDetails().OrderByDesc("created_at").OrderByDesc("id").Limit(limit).Get(ctx)
}

func GetIDsOfPodcastsSubscribedToBy(ctx context.Context, user models.User) ([]string, error) {
	return model.Query[models.PodcastSubscription]().WhereEq("user_id", user.ID).Pluck[string](ctx, "podcast_id")
}

func GetSubscriptionsToPodcastWithUsers(ctx context.Context, podcastID string) ([]models.PodcastSubscription, error) {
	return model.Query[models.PodcastSubscription]().With("user").WhereEq("podcast_id", podcastID).Get(ctx)
}

func HasPodcastSubscribers(ctx context.Context, podcastID string) (bool, error) {
	return model.Query[models.PodcastSubscription]().WhereEq("podcast_id", podcastID).Exists(ctx)
}

// GetEpisodesOfPodcast is the podcast's episodes as the viewer sees them, the newest first.
func GetEpisodesOfPodcast(ctx context.Context, viewer Viewer, podcastID string) ([]models.Song, error) {
	return viewer.playablesWithDetails().
		WhereEq("podcast_id", podcastID).
		OrderByDesc("created_at").
		OrderBy("id").
		Get(ctx)
}

func GetEpisodeIDs(ctx context.Context, podcastID string) ([]string, error) {
	return model.Query[models.Song]().WhereEq("podcast_id", podcastID).Pluck[string](ctx, "id")
}

func GetEpisodeGUIDs(ctx context.Context, podcastID string) ([]string, error) {
	return model.Query[models.Song]().
		WhereEq("podcast_id", podcastID).
		WhereNotNull("episode_guid").
		Pluck[string](ctx, "episode_guid")
}
