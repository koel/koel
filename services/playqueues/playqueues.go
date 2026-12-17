// Package playqueues saves what each user has queued, so they can go on elsewhere.
package playqueues

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/repositories"
	"app/values"
)

func SaveSongs(ctx context.Context, user models.User, songIDs []string) error {
	return saveState(ctx, user, db.Values{"song_ids": values.Lenient[[]string]{V: songIDs}})
}

// PlayQueue is the whole queue of a client that saves everything at once, with the second the current song is at.
type PlayQueue struct {
	SongIDs       []string
	CurrentSongID *string
	Position      int64
	ClientName    *string
}

func SavePlayQueue(ctx context.Context, user models.User, queue PlayQueue) error {
	return saveState(ctx, user, db.Values{
		"song_ids":          values.Lenient[[]string]{V: queue.SongIDs},
		"current_song_id":   queue.CurrentSongID,
		"playback_position": queue.Position,
		"changed_by":        queue.ClientName,
	})
}

// SavePlaybackStatus remembers the song the user plays and the second they're at. A podcast's subscription remembers
// it for each of its episodes.
func SavePlaybackStatus(ctx context.Context, user models.User, song models.Song, position int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		err := saveState(ctx, user, db.Values{"current_song_id": song.ID, "playback_position": position})
		if !song.IsEpisode() || err != nil {
			return err
		}

		return saveEpisodeProgress(ctx, user, song, position)
	})
}

func saveState(ctx context.Context, user models.User, changes db.Values) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := repositories.LockUser(ctx, user.ID); err != nil {
			return err
		}

		empty := db.Values{"song_ids": values.Lenient[[]string]{V: []string{}}}
		state, _, err := model.FirstOrCreate[models.QueueState](ctx, db.Values{"user_id": user.ID}, empty)
		if err != nil {
			return err
		}

		return model.Update(ctx, &state, changes)
	})
}

func saveEpisodeProgress(ctx context.Context, user models.User, episode models.Song, position int64) error {
	subscription, err := repositories.FindPodcastSubscription(ctx, user, *episode.PodcastID)
	if subscription == nil || err != nil {
		return err
	}

	state := subscription.PlaybackState()
	state.CurrentEpisode = &episode.ID
	state.Progresses[episode.ID] = float64(position)

	return model.Update(ctx, subscription, db.Values{"state": values.Lenient[values.PodcastSubscriptionState]{V: state}})
}
