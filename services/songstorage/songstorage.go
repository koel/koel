// Package songstorage reaches song files wherever they're stored.
package songstorage

import (
	"context"
	"os"

	"app/enums"
	"app/models"
	"app/services"
	"app/values"
)

// Storage is where song files live. It finds them by their path within the storage, which is what
// enums.SongStorageType.PathOf gives for a song's location.
type Storage interface {
	// PlayableSource is the file or link a player gets the song from.
	PlayableSource(ctx context.Context, path string) (values.StreamSource, error)

	// DownloadSource is the file or link to save the song from.
	DownloadSource(ctx context.Context, path string) (values.StreamSource, error)

	// LocalFile is the song as a file on this server, and the function that cleans it up.
	LocalFile(ctx context.Context, path string) (string, func(), error)

	// StoreUpload keeps a copy of the file at localPath for the uploader, under a name close to the given one, and gives
	// its location.
	StoreUpload(ctx context.Context, localPath, name string, uploader models.User) (string, error)

	FileSize(ctx context.Context, path string) (int64, error)

	// Delete removes the song, keeping a copy next to it when asked to back it up.
	Delete(ctx context.Context, path string, backup bool) error
}

func For(ctx context.Context, storage enums.SongStorageType) Storage {
	disks := services.From(ctx).Disks

	switch storage {
	case enums.S3Storage, enums.S3LambdaStorage:
		return Cloud{remote: remote{disk: disks.S3, storage: storage}, links: disks.S3}
	case enums.DropboxStorage:
		return Cloud{remote: remote{disk: disks.Dropbox, storage: storage}, links: disks.Dropbox}
	case enums.SFTPStorage:
		return FileServer{remote{disk: disks.SFTP, storage: storage}}
	case enums.WebDAVStorage:
		return FileServer{remote{disk: disks.WebDAV, storage: storage}}
	default:
		return Local{}
	}
}

// IsSupported reports whether Koel may reach songs in the storage, as everything but local storage and S3 Lambda
// needs Koel Plus.
func IsSupported(ctx context.Context, storage enums.SongStorageType) (bool, error) {
	if storage == enums.LocalStorage || storage == enums.S3LambdaStorage {
		return true, nil
	}

	return services.IsPlus(ctx)
}

type Local struct{}

func (Local) PlayableSource(_ context.Context, path string) (values.StreamSource, error) {
	return values.FileSource(path), nil
}

func (Local) DownloadSource(_ context.Context, path string) (values.StreamSource, error) {
	return values.FileSource(path), nil
}

func (Local) LocalFile(_ context.Context, path string) (string, func(), error) {
	return path, func() {}, nil
}

func (Local) Delete(_ context.Context, path string, backup bool) error {
	if backup {
		return os.Rename(path, path+".bak")
	}

	return os.Remove(path)
}
