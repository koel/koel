package jobs

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/queue"

	"app/models"
	"app/resources"
	"app/services/broadcasting"
	"app/services/uploads"
)

// HandleSongUpload goes on the queue only when the uploader's browsers can hear how the upload went.
type HandleSongUpload struct {
	Path     string
	FileName string
	Uploader models.User `queue:"model"`
}

func (HandleSongUpload) JobOptions() queue.Options {
	return queue.Options{Timeout: 15 * time.Minute, Tries: 1}
}

func (job HandleSongUpload) Handle(ctx context.Context) error {
	defer uploads.Unstage(ctx, job.Path)

	song, err := uploads.Handle(ctx, job.Path, job.FileName, job.Uploader)
	if _, isDuplicate := errors.AsType[*uploads.DuplicateError](err); isDuplicate {
		return nil
	}

	if err != nil {
		return err
	}

	view, err := resources.ViewFor(ctx, job.Uploader)
	if err != nil {
		return err
	}

	resource, err := resources.SongUpload(ctx, song, view)
	if err != nil {
		return err
	}

	return broadcasting.SendToUser(ctx, job.Uploader, "song.uploaded", resource)
}
