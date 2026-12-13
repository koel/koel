package jobs

import (
	"context"

	"app/models"
	"app/services/transcoding"
)

// TranscodeSong leaves the time limit to ffmpeg, which stops at TRANSCODE_TIMEOUT.
type TranscodeSong struct {
	Song    models.Song `queue:"model"`
	BitRate int
}

func (job TranscodeSong) Handle(ctx context.Context) error {
	_, err := transcoding.Location(ctx, job.Song, job.BitRate, "")

	return err
}

type CreateSongPreview struct {
	Song models.Song `queue:"model"`
}

func (job CreateSongPreview) Handle(ctx context.Context) error {
	_, err := transcoding.PreviewLocation(ctx, job.Song, "")

	return err
}
