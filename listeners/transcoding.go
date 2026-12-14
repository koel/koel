package listeners

import (
	"context"
	"errors"

	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
	"app/services"
	"app/services/transcoding"
)

// QueueTranscodesOfScannedSong makes the transcode and the preview ahead of the first play, when Koel is set to. It
// doesn't wait for the queue when the song's file is only here for now, which saves fetching the file again.
func QueueTranscodesOfScannedSong(ctx context.Context, event events.SongScanned) error {
	streaming := services.From(ctx).Streaming

	if event.TemporaryCopy != "" {
		return transcodeTemporaryCopy(ctx, event)
	}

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

func transcodeTemporaryCopy(ctx context.Context, event events.SongScanned) error {
	streaming := services.From(ctx).Streaming
	var transcodeErr, previewErr error

	if streaming.TranscodesOnScan && transcoding.IsNeeded(ctx, event.Song) {
		_, transcodeErr = transcoding.Location(ctx, event.Song, streaming.BitRate(), event.TemporaryCopy)
	}

	if streaming.CreatesPreviewsOnScan {
		_, previewErr = transcoding.PreviewLocation(ctx, event.Song, event.TemporaryCopy)
	}

	return errors.Join(transcodeErr, previewErr)
}
