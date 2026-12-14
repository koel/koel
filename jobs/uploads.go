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

	return sendUploadedSong(ctx, song, job.Uploader, nil)
}

// HandlePresignedUpload turns a file that a browser sent straight to cloud storage into a song. Like HandleSongUpload,
// it's only for the queue.
type HandlePresignedUpload struct {
	Location  string
	UploadKey string
	Uploader  models.User `queue:"model"`
}

// JobOptions leave the time to fetch the file.
func (HandlePresignedUpload) JobOptions() queue.Options {
	return queue.Options{Timeout: 30 * time.Minute, Tries: 1}
}

func (job HandlePresignedUpload) Handle(ctx context.Context) error {
	song, err := uploads.HandlePresigned(ctx, job.Location, job.Uploader)
	if duplicate, ok := errors.AsType[*uploads.DuplicateError](err); ok {
		return broadcasting.SendToUser(ctx, job.Uploader, "song.upload_duplicated", map[string]any{
			"upload_key": job.UploadKey,
			"duplicate":  resources.DuplicateUpload(duplicate.Upload),
		})
	}

	if err != nil {
		return err
	}

	return sendUploadedSong(ctx, song, job.Uploader, &job.UploadKey)
}

// Failed also runs for a job that was stopped halfway, whose file may still be there.
func (job HandlePresignedUpload) Failed(ctx context.Context, err error) error {
	return errors.Join(
		uploads.DiscardUnusedFile(ctx, job.Location),
		broadcasting.SendToUser(ctx, job.Uploader, "song.upload_failed", map[string]any{
			"upload_key": job.UploadKey,
			"message":    uploads.MessageOf(err),
		}),
	)
}

func sendUploadedSong(ctx context.Context, song models.Song, uploader models.User, uploadKey *string) error {
	view, err := resources.ViewFor(ctx, uploader)
	if err != nil {
		return err
	}

	resource, err := resources.SongUpload(ctx, song, view)
	if err != nil {
		return err
	}
	resource.UploadKey = uploadKey

	return broadcasting.SendToUser(ctx, uploader, "song.uploaded", resource)
}
