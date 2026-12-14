package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/models"
	"app/services/audioanalysis"
	"app/services/songstorage"
)

const songFetchTime = 30 * time.Minute

type AnalyzeSongAudio struct {
	Song models.Song `queue:"model"`
}

func (AnalyzeSongAudio) JobOptions() queue.Options {
	return queue.Options{Timeout: songFetchTime + audioanalysis.Timeout, Tries: 1}
}

func (job AnalyzeSongAudio) Handle(ctx context.Context) error {
	storageType := job.Song.StorageType()
	path, cleanUp, err := songstorage.For(ctx, storageType).LocalFile(ctx, storageType.PathOf(job.Song.Path))
	if err != nil {
		return err
	}
	defer cleanUp()

	return audioanalysis.AnalyzeSong(ctx, job.Song, path)
}
