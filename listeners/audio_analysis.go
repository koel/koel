package listeners

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
	"app/services"
)

// QueueAnalysisOfScannedSong measures the loudness and draws the waveform ahead of the first play, when Koel Plus is
// set to. It only reports its failures, so that the song's transcodes are still made.
func QueueAnalysisOfScannedSong(ctx context.Context, event events.SongScanned) error {
	koel := services.From(ctx).Koel
	if !koel.AnalyzesAudioOnScan || services.From(ctx).Streaming.FFmpegPath() == "" {
		return nil
	}

	isPlus, err := services.IsPlus(ctx)
	if err == nil && isPlus {
		_, err = queue.OnQueue(koel.AudioAnalysisQueue).Dispatch(ctx, jobs.AnalyzeSongAudio{Song: event.Song})
	}

	if err != nil {
		laravel.Report(ctx, err)
	}

	return nil
}
