package uploads

import (
	"context"
	"errors"

	"app/enums"
	"app/models"
	"app/services/songstorage"
)

// CompletePresigned takes the uploader's file as complete and gives its location, for HandlePresigned.
func CompletePresigned(ctx context.Context, key string, uploader models.User) (string, error) {
	location, err := songstorage.CompleteUpload(ctx, key, uploader)
	if errors.Is(err, songstorage.ErrPendingFileMissing) {
		return "", &FailedError{Message: "The uploaded file could not be stored."}
	}

	return location, err
}

// HandlePresigned scans the file at the location into a song, and removes the file when that fails.
func HandlePresigned(ctx context.Context, location string, uploader models.User) (models.Song, error) {
	upload := &upload{
		storageType: enums.S3Storage,
		storage:     songstorage.For(ctx, enums.S3Storage),
		uploader:    uploader,
		name:        songstorage.OriginalFileName(location),
		location:    location,
	}

	path, cleanUp, err := upload.storage.LocalFile(ctx, upload.storageType.PathOf(location))
	if err != nil {
		upload.takeBack(ctx)

		return models.Song{}, failureOf(ctx, err)
	}
	defer cleanUp()
	upload.path = path

	return process(ctx, upload)
}

// DiscardUnusedFile removes the file at the location, unless it became a song or waits next to one.
func DiscardUnusedFile(ctx context.Context, location string) error {
	isUsed, err := songstorage.IsUsed(ctx, location)
	if isUsed || err != nil {
		return err
	}

	return songstorage.For(ctx, enums.S3Storage).Delete(ctx, enums.S3Storage.PathOf(location), false)
}

// MessageOf is what the uploader may know about the failure.
func MessageOf(err error) string {
	if failed, ok := errors.AsType[*FailedError](err); ok {
		return failed.Message
	}

	return genericFailure
}
