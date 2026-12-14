// Package songstorage reaches song files wherever they're stored.
package songstorage

import (
	"context"
	"fmt"
	"os"

	"app/enums"
	"app/models"
	"app/services"
	"app/values"
)

// Storage is where song files live. Only local storage is reachable for now.
type Storage interface {
	// PlayableSource is the file or link a player gets the song at the location from.
	PlayableSource(ctx context.Context, location string) (values.StreamSource, error)

	// LocalFile is the song at the location as a file on this machine, and the function that cleans it up.
	LocalFile(ctx context.Context, location string) (string, func(), error)

	// StoreUpload keeps a copy of the file at the path for the uploader, under a name close to the given one, and gives
	// its location.
	StoreUpload(ctx context.Context, path, name string, uploader models.User) (string, error)

	FileSize(ctx context.Context, location string) (int64, error)

	// Delete removes the song at the location, keeping a copy next to it when asked to back it up.
	Delete(ctx context.Context, location string, backup bool) error
}

// For finds the storage of the type.
func For(storage enums.SongStorageType) (Storage, error) {
	if storage == enums.LocalStorage {
		return Local{}, nil
	}

	return nil, fmt.Errorf("songstorage: %s storage isn't available", storage.DriverName())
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

func (Local) PlayableSource(_ context.Context, location string) (values.StreamSource, error) {
	return values.FileSource(location), nil
}

func (Local) LocalFile(_ context.Context, location string) (string, func(), error) {
	return location, func() {}, nil
}

func (Local) Delete(_ context.Context, location string, backup bool) error {
	if backup {
		return os.Rename(location, location+".bak")
	}

	return os.Remove(location)
}
