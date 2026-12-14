package library

import (
	"context"
	"time"

	"go.laravel.com/cache"

	"app/support"
)

// uploadTime is how long scans leave a file alone when the upload that put it there crashed.
const uploadTime = 10 * time.Minute

// ClaimUploadPath keeps scans away from the path until ReleaseUploadPath, as the song of an upload is the uploader's and
// not the scan's owner's. It reports false when another upload has the path.
func ClaimUploadPath(ctx context.Context, path string) (bool, error) {
	return uploadClaimOf(path).Acquire(ctx)
}

func ReleaseUploadPath(ctx context.Context, path string) error {
	return uploadClaimOf(path).ForceRelease(ctx)
}

func isBeingUploaded(ctx context.Context, path string) (bool, error) {
	return uploadClaimOf(path).IsLocked(ctx)
}

func uploadClaimOf(path string) *cache.AtomicLock {
	return cache.Lock("upload:path:"+support.SimpleHash(path), uploadTime)
}
