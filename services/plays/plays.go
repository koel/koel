// Package plays counts what users play.
package plays

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
	"app/repositories"
	"app/services/statistics"
)

// Register gives the user's interaction with the song or episode, and whether this play is the first. Only songs
// count toward the listening statistics.
func Register(ctx context.Context, user models.User, song models.Song) (interaction models.Interaction, isFirst bool, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := repositories.LockUser(ctx, user.ID); err != nil {
			return err
		}

		now := date.Now(ctx)
		if !song.IsEpisode() {
			if err := model.Create(ctx, &models.Play{UserID: user.ID, SongID: song.ID, PlayedAt: now}); err != nil {
				return err
			}
		}

		interaction, isFirst, err = model.FirstOrCreate[models.Interaction](ctx, db.Values{"user_id": user.ID, "song_id": song.ID}, nil)
		if err != nil {
			return err
		}

		changes := db.Values{"last_played_at": now, "play_count": interaction.PlayCount + 1}
		if err := model.Update(ctx, &interaction, changes); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.PlaybackStarted{User: user, Song: song})
	})
	if song.IsEpisode() || err != nil {
		return interaction, isFirst, err
	}

	return interaction, isFirst, statistics.MarkPlaysChanged(ctx, user)
}
