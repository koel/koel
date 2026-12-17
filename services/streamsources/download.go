package streamsources

import (
	"context"

	"app/models"
	"app/services/podcasts"
	"app/services/songstorage"
	"app/values"
)

// OfDownload finds the file or link a song downloads from. It is nil for a song whose storage Koel can't reach.
func OfDownload(ctx context.Context, song models.Song) (*values.AudioSource, error) {
	supported, err := songstorage.IsSupported(ctx, song.StorageType())
	if !supported || err != nil {
		return nil, err
	}

	if song.IsEpisode() {
		file, err := podcasts.DownloadedFile(ctx, song)
		if err != nil {
			return nil, err
		}

		return new(values.FileSource(file)), nil
	}

	storage := song.StorageType()
	source, err := songstorage.For(ctx, storage).DownloadSource(ctx, storage.PathOf(song.Path))
	if err != nil {
		return nil, err
	}

	return &source, nil
}
