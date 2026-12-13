package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// QueueState is the songs a viewer queued and where they stopped.
type QueueState struct {
	Songs            []models.Song
	CurrentSong      *models.Song
	PlaybackPosition int64
}

// GetQueueStateOfViewer is empty for a viewer without a stored queue.
func GetQueueStateOfViewer(ctx context.Context, viewer Viewer) (QueueState, error) {
	stored, err := optional(model.Query[models.QueueState]().WhereEq("user_id", viewer.ID).First(ctx))
	if stored == nil || err != nil {
		return QueueState{}, err
	}

	state := QueueState{PlaybackPosition: stored.PlaybackPosition}
	if state.Songs, err = GetSongsInOrder(ctx, viewer, stored.SongIDs.V); err != nil {
		return QueueState{}, err
	}

	if stored.CurrentSongID != nil {
		state.CurrentSong, err = optional(GetSongForViewer(ctx, viewer, *stored.CurrentSongID))
	}

	return state, err
}
