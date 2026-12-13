package jobs

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"

	"app/services"
	"app/services/songstorage"
	"app/values"
)

// DeleteSongFiles removes the files deleted songs and their transcodes left behind. One that can't be removed is
// logged.
type DeleteSongFiles struct {
	Files          []values.StoredFile
	TranscodeFiles []values.StoredFile
}

func (job DeleteSongFiles) Handle(ctx context.Context) error {
	koel := services.From(ctx).Koel

	for _, file := range job.TranscodeFiles {
		if err := deleteTranscodeFile(ctx, file); err != nil {
			slog.ErrorContext(ctx, "Failed to remove transcode file", "location", file.Location, "error", err)
		}
	}

	if len(job.Files) == 0 {
		return nil
	}

	storage, err := songstorage.For(koel.StorageDriver)
	if err != nil {
		return err
	}

	for _, file := range job.Files {
		if err := storage.Delete(ctx, file.Location, koel.BacksUpOnDelete); err != nil {
			slog.ErrorContext(ctx, "Failed to remove song file", "path", file.Location, "error", err)
		}
	}

	return nil
}

// deleteTranscodeFile reaches a cloud song's transcodes in its bucket. Every other song's are on this server.
func deleteTranscodeFile(ctx context.Context, file values.StoredFile) error {
	if !file.Storage.IsCloud() {
		err := os.Remove(file.Location)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}

		return err
	}

	storage, err := songstorage.For(file.Storage)
	if err != nil {
		return err
	}

	return storage.Delete(ctx, file.Location, false)
}
