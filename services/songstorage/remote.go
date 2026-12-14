package songstorage

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/str"

	"app/enums"
	"app/models"
	"app/services"
	"app/services/remotedisk"
	"app/support"
	"app/values"
)

const (
	temporaryFolder = "tmp"
	longestKeyName  = longestFileName - len(".bak")

	// copyLockTime is how long a copy blocks the next one when Koel is stopped meanwhile. Until then, it's kept locked.
	copyLockTime     = 2 * time.Minute
	copyLockWaitTime = 2 * time.Minute

	// copyRefreshAge is well before koel:clean-up-temp-files takes a copy for abandoned.
	copyRefreshAge = 12 * time.Hour
)

// keyPrefix is what newKey puts in front of the uploaded file's own name.
var keyPrefix = regexp.MustCompile(`^[^_]+__[^_]+__(.)`)

// remote is what the storages off this server have in common.
type remote struct {
	disk    remotedisk.Disk
	storage enums.SongStorageType
}

// StoreUpload removes what a failed upload left, as the storage may have the file, or a part of it, all the same.
func (remote remote) StoreUpload(ctx context.Context, localPath, name string, uploader models.User) (string, error) {
	key := newKey(name, uploader)

	if err := remote.disk.Upload(ctx, localPath, key); err != nil {
		return "", errors.Join(err, remote.disk.Delete(context.WithoutCancel(ctx), key))
	}

	return remote.locationOf(ctx, key), nil
}

func (remote remote) locationOf(ctx context.Context, key string) string {
	root := string(remote.storage) + "://"
	if remote.storage == enums.S3Storage {
		root += services.From(ctx).Koel.AWSBucket + "/"
	}

	return root + key
}

func (remote remote) FileSize(ctx context.Context, path string) (int64, error) {
	return remote.disk.Size(ctx, path)
}

func (remote remote) LocalFile(ctx context.Context, path string) (string, func(), error) {
	copied, err := remote.download(ctx, path)

	return copied, func() { _ = os.Remove(copied) }, err
}

// download copies the file to the folder that koel:clean-up-temp-files empties, in case Koel is stopped before it
// removes the copy.
func (remote remote) download(ctx context.Context, path string) (string, error) {
	destination := services.From(ctx).Koel.ArtifactPath(filepath.Join(temporaryFolder, str.ULID()+shortExtension(path)))
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return "", err
	}

	file, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}

	err = remote.disk.Download(ctx, path, file)
	if err = errors.Join(err, file.Close()); err != nil {
		_ = os.Remove(destination)

		return "", err
	}

	return destination, nil
}

// deleteWithBackup deletes the file even when its backup fails.
func (remote remote) deleteWithBackup(ctx context.Context, path, backupPath string) error {
	if err := remote.disk.Copy(ctx, path, backupPath); err != nil {
		slog.ErrorContext(ctx, "Failed to back up a song file", "path", path, "error", err)
	}

	return remote.disk.Delete(ctx, path)
}

// Cloud is storage that gives players temporary links, and that keeps the songs' transcodes too.
type Cloud struct {
	remote
	links remotedisk.LinkingDisk
}

func (cloud Cloud) PlayableSource(ctx context.Context, path string) (values.StreamSource, error) {
	link, err := cloud.links.TemporaryLink(ctx, path)

	return values.RedirectSource(link), err
}

func (cloud Cloud) DownloadSource(ctx context.Context, path string) (values.StreamSource, error) {
	return cloud.PlayableSource(ctx, path)
}

func (cloud Cloud) Delete(ctx context.Context, path string, backup bool) error {
	if backup {
		return cloud.deleteWithBackup(ctx, path, "backup/"+path+".bak")
	}

	return cloud.disk.Delete(ctx, path)
}

func (cloud Cloud) StoreTranscode(ctx context.Context, localPath, path string) error {
	return cloud.disk.Upload(ctx, localPath, path)
}

// FileServer is storage only Koel can reach, so it sends players copies of the files.
type FileServer struct {
	remote
}

// PlayableSource is a copy that later plays use again, since a player asks for a song many times, in ranges.
func (server FileServer) PlayableSource(ctx context.Context, path string) (values.StreamSource, error) {
	sum := sha1.Sum([]byte(string(server.storage) + ":" + path))
	name := "stream_" + hex.EncodeToString(sum[:]) + shortExtension(path)
	reusableCopy := services.From(ctx).Koel.ArtifactPath(filepath.Join(temporaryFolder, name))

	if isReusable(reusableCopy) {
		return values.FileSource(reusableCopy), nil
	}

	// A player that moves on must not stop the copy that others wait for, and that it asks for again soon.
	detached := context.WithoutCancel(ctx)
	lock := cache.Lock(support.CacheKey("reusable local copy", string(server.storage), path), copyLockTime)
	err := lock.BlockRun(ctx, copyLockWaitTime, func(context.Context) error {
		if isReusable(reusableCopy) {
			return nil
		}

		return keepLocked(detached, lock, func() error {
			copied, err := server.download(detached, path)
			if err != nil {
				return err
			}

			return os.Rename(copied, reusableCopy)
		})
	})

	return values.FileSource(reusableCopy), err
}

// keepLocked refreshes the lock while the work goes on, however long it takes. It stops before the lock is released,
// since refreshing a free lock takes it again.
func keepLocked(ctx context.Context, lock *cache.AtomicLock, work func() error) error {
	done := make(chan struct{})
	var refreshing sync.WaitGroup
	defer refreshing.Wait()
	defer close(done)

	refreshing.Go(func() {
		ticker := time.NewTicker(copyLockTime / 4)
		defer ticker.Stop()

		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				if _, err := lock.Refresh(ctx); err != nil {
					laravel.Report(ctx, err)
				}
			}
		}
	})

	return work()
}

// isReusable keeps a copy in use from being cleaned up. It seldom does, as players take a file with another
// modification time for a different one.
func isReusable(reusableCopy string) bool {
	info, err := os.Stat(reusableCopy)
	if err != nil {
		return false
	}

	if now := time.Now(); now.Sub(info.ModTime()) > copyRefreshAge {
		return os.Chtimes(reusableCopy, now, now) == nil
	}

	return true
}

func (server FileServer) DownloadSource(ctx context.Context, path string) (values.StreamSource, error) {
	copied, err := server.download(ctx, path)

	return values.StreamSource{Path: copied, FileName: OriginalFileName(path), IsTemporary: true}, err
}

func (server FileServer) Delete(ctx context.Context, path string, backup bool) error {
	if backup {
		return server.deleteWithBackup(ctx, path, path+".bak")
	}

	return server.disk.Delete(ctx, path)
}

// newKey is a name no other upload has, which starts with who uploaded the file.
func newKey(name string, uploader models.User) string {
	prefix := publicIDOf(uploader) + "__" + str.ULID() + "__"

	return prefix + safeFileName(name, longestKeyName-len(prefix))
}

func publicIDOf(user models.User) string {
	if user.PublicID == nil {
		return ""
	}

	return *user.PublicID
}

// OriginalFileName is the name the uploaded file had.
func OriginalFileName(location string) string {
	return keyPrefix.ReplaceAllString(path.Base(location), "$1")
}

func shortExtension(name string) string {
	const longest = 10

	if extension := path.Ext(name); len(extension) <= longest {
		return extension
	}

	return ""
}

// TryWriting checks that Koel can use the storage, which is one off this server.
func TryWriting(ctx context.Context, storage enums.SongStorageType) error {
	switch storage := For(ctx, storage).(type) {
	case Cloud:
		return TryWritingTo(ctx, storage.disk)
	case FileServer:
		return TryWritingTo(ctx, storage.disk)
	default:
		return nil
	}
}

// TryWritingTo writes a file to the disk and removes it again.
func TryWritingTo(ctx context.Context, disk remotedisk.Disk) error {
	file, err := os.CreateTemp("", "koel-test-*.txt")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	_, err = file.WriteString("Koel test file")
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}

	name := filepath.Base(file.Name())
	if err := disk.Upload(ctx, file.Name(), name); err != nil {
		return err
	}

	return disk.Delete(ctx, name)
}
