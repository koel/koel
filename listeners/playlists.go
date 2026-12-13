package listeners

import (
	"context"

	"go.laravel.com/model"

	"app/events"
	"app/jobs"
	"app/models"
	"app/services/images"
)

func DeleteReplacedPlaylistCover(ctx context.Context, event model.Updated[models.Playlist]) error {
	if change, ok := event.Changed("cover"); ok {
		return images.DeleteReplaced(ctx, change.Old.(*string), false)
	}

	return nil
}

func DeleteCoverOfDeletedPlaylist(ctx context.Context, event model.Deleted[models.Playlist]) error {
	return images.DeleteReplaced(ctx, event.Model.Cover, false)
}

// QueuePublicizingOfPlaylistSongs lets the new collaborator play the owner's songs in the playlist.
func QueuePublicizingOfPlaylistSongs(event events.PlaylistCollaboratorJoined) jobs.PublicizePlaylistSongs {
	return jobs.PublicizePlaylistSongs{PlaylistID: event.PlaylistID}
}
