package console

import (
	"context"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/queue"

	"app/jobs"
	"app/repositories"
	"app/services/songstorage"
)

type CreateSongPreviews struct{}

func (*CreateSongPreviews) Name() string { return "koel:create-song-previews" }

func (*CreateSongPreviews) Description() string {
	return "Create 30-second previews of songs that do not have one yet, for embeds in Preview mode"
}

func (*CreateSongPreviews) Run(ctx context.Context, c *console.Console) error {
	total, err := repositories.CountSongsWithoutPreview(ctx)
	if err != nil {
		return err
	}

	if total == 0 {
		c.Info("Every song already has a preview.")

		return nil
	}

	var started, failed, skipped int
	progress := c.Progress(total, "Creating previews")

	for song, err := range repositories.LazyGetSongsWithoutPreview(ctx) {
		if err != nil {
			progress.Fail("Creating previews failed.")

			return err
		}

		supported, err := songstorage.IsSupported(ctx, song.StorageType())
		if err != nil {
			progress.Fail("Creating previews failed.")

			return err
		}

		if !supported {
			skipped++
		} else if _, err := queue.Dispatch(ctx, jobs.CreateSongPreview{Song: song}); err != nil {
			laravel.Report(ctx, err)
			failed++
		} else {
			started++
		}

		progress.Advance(1)
	}

	progress.Finish("Done.")

	c.Table([]string{"Result", "Songs"}, [][]string{
		{"Created or queued", strconv.Itoa(started)},
		{"Failed", strconv.Itoa(failed)},
		{"Skipped (storage needs Koel Plus)", strconv.Itoa(skipped)},
	})

	return nil
}
