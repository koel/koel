package jobs

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"time"

	"go.laravel.com/queue"

	"app/enums"
	"app/services"
	"app/services/songstorage"
	"app/services/transcoding"
	"app/values"
)

// DeleteSongFiles removes the files deleted songs and their transcodes left behind. One that can't be removed is
// logged.
type DeleteSongFiles struct {
	Files          []values.StoredFile
	TranscodeFiles []values.StoredFile
}

// JobOptions leave the time to delete a batch of files one by one, each copied first when Koel backs them up.
func (DeleteSongFiles) JobOptions() queue.Options {
	return queue.Options{Timeout: 2 * time.Hour, Tries: 1}
}

func (job DeleteSongFiles) Handle(ctx context.Context) error {
	for _, file := range job.TranscodeFiles {
		if err := deleteTranscodeFile(ctx, file); err != nil {
			slog.ErrorContext(ctx, "Failed to remove transcode file", "location", file.Location, "error", err)
		}
	}

	for _, file := range job.Files {
		if err := deleteSongFile(ctx, file); err != nil {
			slog.ErrorContext(ctx, "Failed to remove song file", "path", file.Location, "error", err)
		}
	}

	return nil
}

// deleteSongFile leaves S3 Lambda songs in their bucket, which isn't Koel's to change.
func deleteSongFile(ctx context.Context, file values.StoredFile) error {
	if file.Storage == enums.S3LambdaStorage {
		return nil
	}

	return songstorage.For(ctx, file.Storage).Delete(ctx, file.Location, services.From(ctx).Koel.BacksUpOnDelete)
}

// deleteTranscodeFile reaches a cloud song's transcodes next to the song. Every other one is on this server.
func deleteTranscodeFile(ctx context.Context, file values.StoredFile) error {
	if transcoding.IsKeptInCloud(file.Storage, file.Location) {
		return songstorage.For(ctx, file.Storage).Delete(ctx, file.Location, false)
	}

	err := os.Remove(file.Location)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	return err
}
