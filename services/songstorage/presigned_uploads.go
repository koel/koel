package songstorage

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"regexp"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/web"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/remotedisk"
	"app/support"
)

const (
	pendingFolder = "pending"

	// completionMemory is well after the link to a pending file ends.
	completionMemory = 24 * time.Hour
)

var pendingKey = regexp.MustCompile(`^` + pendingFolder + `/((.*?)__[0-9A-Za-z]{26}__[^/\\]+)$`)

var (
	ErrNoPresignedUploads = &web.Error{Status: http.StatusNotImplemented, Message: "This storage does not support presigned uploads."}
	ErrNotUploadersKey    = &web.Error{Status: http.StatusForbidden}
	ErrUploadCompleted    = &web.Error{Status: http.StatusConflict, Message: "This upload has already been completed."}
	ErrUploadTooLarge     = &web.Error{Status: http.StatusRequestEntityTooLarge, Message: "The uploaded file is too large."}
	ErrPendingFileMissing = errors.New("the pending upload has no file")
)

// PresignedUpload is a link the browser sends one file to, straight to the bucket. The file stays pending under the
// key until the browser says that the upload is complete.
type PresignedUpload struct {
	Key string
	remotedisk.SignedUpload
}

func PresignUpload(ctx context.Context, name string, size int64, uploader models.User) (PresignedUpload, error) {
	if err := requirePresignedUploads(ctx); err != nil {
		return PresignedUpload{}, err
	}

	key := pendingFolder + "/" + newKey(name, uploader)
	signed, err := services.From(ctx).UploadSigner.Sign(ctx, key, size)

	return PresignedUpload{Key: key, SignedUpload: signed}, err
}

func requirePresignedUploads(ctx context.Context) error {
	if services.From(ctx).Koel.StorageDriver != enums.S3Storage {
		return ErrNoPresignedUploads
	}

	return nil
}

// CompleteUpload moves the uploader's pending file to where songs are, once, and gives its location. The link to the
// pending file may still work then, so a second file sent to it must not replace the first.
func CompleteUpload(ctx context.Context, key string, uploader models.User) (string, error) {
	if err := requirePresignedUploads(ctx); err != nil {
		return "", err
	}

	match := pendingKey.FindStringSubmatch(key)
	if match == nil || match[2] == "" || match[2] != support.ValueOf(uploader.PublicID) {
		return "", ErrNotUploadersKey
	}

	destination := match[1]
	bucket := For(ctx, enums.S3Storage).(Cloud)
	completedKey := support.CacheKey("completed upload", key)

	isFirst, err := cache.Add(ctx, completedKey, true, completionMemory)
	if err != nil {
		return "", err
	}

	if !isFirst {
		return "", ErrUploadCompleted
	}

	if err := bucket.complete(ctx, key, destination); err != nil {
		return "", errors.Join(err, cache.Forget(context.WithoutCancel(ctx), completedKey))
	}

	return bucket.locationOf(ctx, destination), nil
}

// complete doesn't ask the bucket whether the destination is free: S3 refuses to say so to credentials that may not
// list the bucket.
func (cloud Cloud) complete(ctx context.Context, key, destination string) error {
	isUsed, err := IsUsed(ctx, cloud.locationOf(ctx, destination))
	if err != nil {
		return err
	}

	if isUsed {
		return ErrUploadCompleted
	}

	size, err := cloud.disk.Size(ctx, key)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrPendingFileMissing
	}
	if err != nil {
		return err
	}

	if size > services.From(ctx).Koel.PresignedUploadMaxBytes() {
		return ErrUploadTooLarge
	}

	if err := cloud.disk.Copy(ctx, key, destination); err != nil {
		return err
	}

	if err := cloud.disk.Delete(ctx, key); err != nil {
		laravel.Report(ctx, err)
	}

	return nil
}

// IsUsed reports whether the file at the location is a song, or waits next to one.
func IsUsed(ctx context.Context, location string) (bool, error) {
	song, err := repositories.FindSongByPath(ctx, location)
	if song != nil || err != nil {
		return song != nil, err
	}

	return repositories.HasDuplicateUploadAt(ctx, location)
}
