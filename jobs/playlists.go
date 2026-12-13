package jobs

import (
	"context"

	"app/repositories"
	"app/services/library"
)

// PublicizePlaylistSongs lets the playlist's members play the owner's songs in it.
type PublicizePlaylistSongs struct {
	PlaylistID string
}

func (job PublicizePlaylistSongs) Handle(ctx context.Context) error {
	playlist, err := repositories.GetPlaylistWithMembers(ctx, job.PlaylistID)
	if err != nil {
		return err
	}

	owner, ok := playlist.Owner()
	if !ok {
		return nil
	}

	return library.PublicizePlaylistSongsOf(ctx, playlist, owner)
}
