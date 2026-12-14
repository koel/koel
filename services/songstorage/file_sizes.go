package songstorage

import (
	"context"
	"errors"
	"io/fs"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/models"
)

// FileSizeOutcome is what became of a song without a file size.
type FileSizeOutcome int

const (
	FileSizeFilled FileSizeOutcome = iota
	FileNotFound
	StorageUnsupported
)

// FillMissingFileSize takes a file it can't reach for missing.
func FillMissingFileSize(ctx context.Context, song models.Song) (FileSizeOutcome, error) {
	supported, err := IsSupported(ctx, song.StorageType())
	if !supported || err != nil {
		return StorageUnsupported, err
	}

	size, err := fileSizeOf(ctx, song)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			laravel.Report(ctx, err)
		}

		return FileNotFound, nil
	}

	_, err = model.Query[models.Song]().WhereEq("id", song.ID).Update(ctx, map[string]any{"file_size": size})

	return FileSizeFilled, err
}

func fileSizeOf(ctx context.Context, song models.Song) (int64, error) {
	storage := song.StorageType()

	return For(ctx, storage).FileSize(ctx, storage.PathOf(song.Path))
}

func (Local) FileSize(_ context.Context, path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}

	if !info.Mode().IsRegular() {
		return 0, fs.ErrNotExist
	}

	return info.Size(), nil
}
