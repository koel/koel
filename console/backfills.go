package console

import (
	"context"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/repositories"
	"app/services/library"
	"app/services/songstorage"
)

type GenerateSmallCovers struct{}

func (*GenerateSmallCovers) Name() string { return "koel:generate-small-covers" }

func (*GenerateSmallCovers) Description() string {
	return "Generate the small album covers used in lists, for albums that have none yet."
}

func (*GenerateSmallCovers) Run(ctx context.Context, c *console.Console) error {
	total, err := repositories.CountAlbumsWithoutSmallCover(ctx)
	if err != nil {
		return err
	}

	progress := c.Progress(total, "Generating small covers...")

	for album, err := range repositories.LazyGetAlbumsWithoutSmallCover(ctx) {
		if err != nil {
			progress.Fail("Generating small covers failed.")

			return err
		}

		if err := library.GenerateAlbumSmallCover(ctx, &album); err != nil {
			laravel.Report(ctx, err)
		}

		progress.Advance(1)
	}

	progress.Finish("Small covers generated.")

	return nil
}

type FillFileSizes struct{}

func (*FillFileSizes) Name() string { return "koel:fill-file-sizes" }

func (*FillFileSizes) Description() string {
	return "Record the file size of songs that do not have one yet."
}

func (*FillFileSizes) Run(ctx context.Context, c *console.Console) error {
	total, err := repositories.CountSongsWithoutFileSize(ctx)
	if err != nil {
		return err
	}

	if total == 0 {
		c.Info("Every song already has a file size.")

		return nil
	}

	var filled, missing, skipped int
	progress := c.Progress(total, "Filling file sizes")

	for song, err := range repositories.LazyGetSongsWithoutFileSize(ctx) {
		if err != nil {
			progress.Fail("Filling file sizes failed.")

			return err
		}

		outcome, err := songstorage.FillMissingFileSize(ctx, song)
		if err != nil {
			progress.Fail("Filling file sizes failed.")

			return err
		}

		switch outcome {
		case songstorage.FileSizeFilled:
			filled++
		case songstorage.FileNotFound:
			missing++
		case songstorage.StorageUnsupported:
			skipped++
		}

		progress.Advance(1)
	}

	progress.Finish("Done.")

	if filled > 0 {
		if err := library.MarkChanged(ctx); err != nil {
			return err
		}
	}

	c.Table([]string{"Result", "Songs"}, [][]string{
		{"Filled", strconv.Itoa(filled)},
		{"File not found", strconv.Itoa(missing)},
		{"Skipped (storage needs Koel Plus)", strconv.Itoa(skipped)},
	})

	return nil
}
