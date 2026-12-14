package console

import (
	"context"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/date"

	"app/repositories"
	"app/services"
	"app/services/library"
	"app/services/uploads"
)

// Tidy stays for the scripts that still call it.
type Tidy struct{}

func (*Tidy) Name() string        { return "koel:tidy" }
func (*Tidy) Description() string { return "Renamed to koel:prune" }

func (*Tidy) Run(_ context.Context, c *console.Console) error {
	c.Warn("koel:tidy has been renamed. Use koel:prune instead.")

	return nil
}

type Prune struct {
	dryRun bool
}

func (*Prune) Name() string        { return "koel:prune" }
func (*Prune) Description() string { return "Remove empty artists, albums, and genres" }

func (prune *Prune) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&prune.dryRun, "dry-run", false, "List what would be removed, without removing it")
}

func (prune *Prune) Run(ctx context.Context, c *console.Console) error {
	result, err := library.Prune(ctx, prune.dryRun)
	if err != nil {
		return err
	}

	if !prune.dryRun {
		c.Infof("%d empty artist(s), %d album(s), and %d genre(s) removed.",
			len(result.Artists), len(result.Albums), len(result.Genres))

		return nil
	}

	c.Info("Dry run: no changes made.")
	c.Infof("Found %d empty artist(s), %d empty album(s), and %d empty genre(s).",
		len(result.Artists), len(result.Albums), len(result.Genres))

	for _, artist := range result.Artists {
		c.Linef("Artist: %s (ID: %s)", artist.Name(), artist.ID)
	}

	for _, album := range result.Albums {
		c.Linef("Album: %s (ID: %s)", album.Name(), album.ID)
	}

	for _, genre := range result.Genres {
		c.Linef("Genre: %s (ID: %s)", genre.Name, genre.PublicID)
	}

	return nil
}

type CleanUpTempFiles struct {
	age uint
}

func (*CleanUpTempFiles) Name() string { return "koel:clean-up-temp-files" }

func (*CleanUpTempFiles) Description() string {
	return "Remove temporary files older than a certain age"
}

func (command *CleanUpTempFiles) Flags(flags *flag.FlagSet) {
	flags.UintVar(&command.age, "age", 1440, "The age of temporary files to remove in minutes")
}

func (command *CleanUpTempFiles) Run(ctx context.Context, c *console.Console) error {
	oldest := date.Now(ctx).Add(-time.Duration(command.age) * time.Minute)
	deleted := 0

	for _, path := range filesModifiedBefore(services.From(ctx).Koel.ArtifactPath("tmp"), oldest) {
		if err := os.Remove(path); err != nil {
			laravel.Report(ctx, err)

			continue
		}

		c.Infof("Deleted %s", path)
		deleted++
	}

	if deleted == 0 {
		c.Infof("No temporary files older than %d minutes to delete.", command.age)
	} else {
		c.Infof("Deleted %d temporary files older than %d minutes.", deleted, command.age)
	}

	return nil
}

// filesModifiedBefore passes over what it can't read, and doesn't follow links.
func filesModifiedBefore(folder string, moment time.Time) []string {
	var paths []string
	_ = filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return nil
		}

		if info, err := entry.Info(); err == nil && info.ModTime().Before(moment) {
			paths = append(paths, path)
		}

		return nil
	})

	return paths
}

type CleanUpDuplicateUploads struct {
	days uint
}

func (*CleanUpDuplicateUploads) Name() string { return "koel:clean-up-duplicate-uploads" }

func (*CleanUpDuplicateUploads) Description() string {
	return "Remove stale duplicate upload entries and their associated files."
}

func (command *CleanUpDuplicateUploads) Flags(flags *flag.FlagSet) {
	flags.UintVar(&command.days, "days", 7, "Remove entries older than this many days")
}

func (command *CleanUpDuplicateUploads) Run(ctx context.Context, c *console.Console) error {
	if command.days == 0 {
		c.Error("--days must be at least 1")

		return console.Exit(1)
	}

	stale, err := repositories.GetDuplicateUploadsCreatedBefore(ctx, date.Now(ctx).AddDate(0, 0, -int(command.days)))
	if err != nil {
		return err
	}

	if len(stale) == 0 {
		c.Info("No stale duplicate uploads found.")

		return nil
	}

	if err := uploads.DiscardDuplicates(ctx, stale); err != nil {
		return err
	}

	c.Infof("%d stale duplicate upload(s) removed.", len(stale))

	return nil
}
