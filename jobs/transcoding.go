package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/models"
	"app/services/transcoding"
)

// transcodingOptions outlast any TRANSCODE_TIMEOUT, at which ffmpeg stops on its own.
var transcodingOptions = queue.Options{Timeout: 24 * time.Hour, Tries: 1}

type TranscodeSong struct {
	Song    models.Song `queue:"model"`
	BitRate int
}

func (TranscodeSong) JobOptions() queue.Options { return transcodingOptions }

func (job TranscodeSong) Handle(ctx context.Context) error {
	_, err := transcoding.Location(ctx, job.Song, job.BitRate, "")

	return err
}

type CreateSongPreview struct {
	Song models.Song `queue:"model"`
}

func (CreateSongPreview) JobOptions() queue.Options { return transcodingOptions }

func (job CreateSongPreview) Handle(ctx context.Context) error {
	_, err := transcoding.PreviewLocation(ctx, job.Song, "")

	return err
}
