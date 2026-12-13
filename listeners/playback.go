package listeners

import (
	"context"

	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
	"app/services/lastfm"
	"app/services/scrobbling"
)

func QueueNowPlayingUpdate(ctx context.Context, event events.PlaybackStarted) error {
	if event.Song.IsEpisode() || !scrobbling.IsConnected(ctx, event.User) {
		return nil
	}

	_, err := queue.Dispatch(ctx, jobs.UpdateNowPlaying{User: event.User, Song: event.Song})

	return err
}

func QueueSyncOfLovesToLastFM(ctx context.Context, event events.SongFavoritesChanged) error {
	if lastfm.SessionKey(ctx, event.User) == "" {
		return nil
	}

	_, err := queue.Dispatch(ctx, jobs.SyncLovesToLastFM{
		User:         event.User,
		SongIDs:      event.SongIDs,
		AreFavorites: event.AreFavorites,
	})

	return err
}
