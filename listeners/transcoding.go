package listeners

import (
	"context"

	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
	"app/services"
	"app/services/transcoding"
)

// QueueTranscodesOfScannedSong makes the transcode and the preview ahead of the first play, when Koel is set to.
func QueueTranscodesOfScannedSong(ctx context.Context, event events.SongScanned) error {
	streaming := services.From(ctx).Streaming

	if streaming.TranscodesOnScan && transcoding.IsNeeded(ctx, event.Song) {
		job := jobs.TranscodeSong{Song: event.Song, BitRate: streaming.BitRate()}
		if _, err := queue.Dispatch(ctx, job); err != nil {
			return err
		}
	}

	if !streaming.CreatesPreviewsOnScan || event.Song.IsEpisode() {
		return nil
	}

	_, err := queue.Dispatch(ctx, jobs.CreateSongPreview{Song: event.Song})

	return err
}
