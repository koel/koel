// Package downloads finds the file or link a song downloads from.
package downloads

import (
	"context"

	"app/models"
	"app/services/songstorage"
	"app/values"
)

// SourceOf is nil for a song whose storage Koel can't reach.
func SourceOf(ctx context.Context, song models.Song) (*values.StreamSource, error) {
	supported, err := songstorage.IsSupported(ctx, song.StorageType())
	if !supported || err != nil {
		return nil, err
	}

	storage, err := songstorage.For(song.StorageType())
	if err != nil {
		return nil, err
	}

	source, err := storage.PlayableSource(ctx, song.StorageType().PathOf(song.Path))
	if err != nil {
		return nil, err
	}

	return &source, nil
}
