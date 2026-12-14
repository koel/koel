package uploads

import (
	"context"
	"path/filepath"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
	"app/repositories"
	"app/services"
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

func keep(ctx context.Context, upload models.DuplicateUpload) (models.Song, error) {
	storage, err := songstorage.For(services.From(ctx).Koel.StorageDriver)
	if err != nil {
		return models.Song{}, err
	}

	name := filepath.Base(upload.Location)
	if upload.FileName != nil {
		name = *upload.FileName
	}

	song, err := scan(ctx, storage, upload.Location, name, *upload.User)
	if err != nil {
		return models.Song{}, failureOf(ctx, err)
	}

	if err := model.Delete(context.WithoutCancel(ctx), &upload); err != nil {
		forgetSong(ctx, upload.Location, *upload.User)

		return models.Song{}, failureOf(ctx, err)
	}
	announce(ctx, song, *upload.User)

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

		file := values.StoredFile{Location: upload.Location, Storage: upload.Storage}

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
