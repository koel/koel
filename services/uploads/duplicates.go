package uploads

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
	"app/repositories"
	"app/services/songstorage"
	"app/values"
)

// KeepDuplicates makes each upload a song after all. One that fails goes on waiting without stopping the others,
// and fails the call only when nothing was kept.
func KeepDuplicates(ctx context.Context, uploads []models.DuplicateUpload) ([]models.Song, error) {
	var kept []models.Song
	var failure error

	for _, upload := range uploads {
		err := whileWaiting(ctx, upload, func(ctx context.Context, upload models.DuplicateUpload) error {
			song, err := keep(ctx, upload)
			if err == nil {
				kept = append(kept, song)
			}

			return err
		})
		if err != nil {
			failure = err
		}
	}

	if len(kept) == 0 {
		return nil, failure
	}

	return kept, nil
}

func keep(ctx context.Context, duplicate models.DuplicateUpload) (models.Song, error) {
	storage := songstorage.For(ctx, duplicate.Storage)
	path, cleanUp, err := storage.LocalFile(ctx, duplicate.Storage.PathOf(duplicate.Location))
	if err != nil {
		return models.Song{}, failureOf(ctx, err)
	}
	defer cleanUp()

	upload := &upload{
		storageType: duplicate.Storage,
		storage:     storage,
		uploader:    *duplicate.User,
		name:        songstorage.OriginalFileName(duplicate.Location),
		path:        path,
		location:    duplicate.Location,
	}
	if duplicate.FileName != nil {
		upload.name = *duplicate.FileName
	}

	song, err := upload.scan(ctx)
	if err != nil {
		return models.Song{}, failureOf(ctx, err)
	}

	if err := model.Delete(context.WithoutCancel(ctx), &duplicate); err != nil {
		upload.forgetSong(ctx)

		return models.Song{}, failureOf(ctx, err)
	}
	upload.announce(ctx, song)

	return song, nil
}

// DiscardDuplicates removes the uploads, and then their files.
func DiscardDuplicates(ctx context.Context, uploads []models.DuplicateUpload) error {
	for _, upload := range uploads {
		if err := whileWaiting(ctx, upload, discard); err != nil {
			return err
		}
	}

	return nil
}

func discard(ctx context.Context, upload models.DuplicateUpload) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, &upload); err != nil {
			return err
		}

		file := values.StoredFile{Location: upload.Storage.PathOf(upload.Location), Storage: upload.Storage}

		return event.Dispatch(ctx, events.SongsDeleted{Files: []values.StoredFile{file}})
	})
}

// whileWaiting decides about an upload once: it does nothing when another request is deciding or has decided.
func whileWaiting(ctx context.Context, upload models.DuplicateUpload, decide func(context.Context, models.DuplicateUpload) error) error {
	lock := cache.Lock("keep-duplicate-upload."+upload.ID, processingTime)
	_, err := lock.Run(ctx, func(ctx context.Context) error {
		waiting, err := repositories.FindDuplicateUpload(ctx, upload.ID)
		if waiting == nil || err != nil {
			return err
		}

		return decide(ctx, *waiting)
	})

	return err
}
