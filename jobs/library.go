package jobs

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/queue"

	"app/models"
	"app/services/broadcasting"
	"app/services/library"
	"app/services/scanning"
)

const progressInterval = time.Second

// PruneLibrary is debounced, so many deletions in a row prune once.
type PruneLibrary struct{}

func (PruneLibrary) JobOptions() queue.Options {
	return queue.Options{DebounceFor: 10 * time.Second, MaxWait: time.Minute}
}

func (PruneLibrary) Handle(ctx context.Context) error {
	if _, err := library.Prune(ctx, false); err != nil {
		return err
	}

	return library.DeleteEmptyFolders(ctx)
}

type GenerateAlbumThumbnail struct {
	Album models.Album `queue:"model"`
}

func (job GenerateAlbumThumbnail) Handle(ctx context.Context) error {
	return library.GenerateAlbumThumbnail(ctx, job.Album)
}

type GenerateAlbumSmallCover struct {
	Album models.Album `queue:"model"`
}

func (job GenerateAlbumSmallCover) Handle(ctx context.Context) error {
	return library.GenerateAlbumSmallCover(ctx, &job.Album)
}

// ScanMediaFolder scans the library Settings points at, telling the owner's browsers how far it got about once a
// second.
type ScanMediaFolder struct {
	MediaPath string
	Owner     models.User `queue:"model"`
}

func (ScanMediaFolder) JobOptions() queue.Options {
	return queue.Options{Timeout: 24 * time.Hour, Tries: 1}
}

func (job ScanMediaFolder) Handle(ctx context.Context) error {
	reporter := progressReporter{owner: job.Owner}
	config := library.ScanConfiguration{Owner: job.Owner, MakesPublic: true, ExtractsFolderStructure: true}

	_, err := scanning.ScanMediaFolder(ctx, job.MediaPath, config, func(scanned, total int) {
		reporter.report(ctx, scanned, total)
	})
	if err != nil {
		return err
	}

	if err := reporter.flush(ctx); err != nil {
		return err
	}

	return broadcasting.SendToUser(ctx, job.Owner, "library.scan_completed", map[string]any{})
}

func (job ScanMediaFolder) Failed(ctx context.Context, _ error) error {
	return broadcasting.SendToUser(ctx, job.Owner, "library.scan_failed", map[string]any{})
}

type progressReporter struct {
	owner      models.User
	lastSentAt time.Time
	unsent     *[2]int
	err        error
}

func (reporter *progressReporter) report(ctx context.Context, scanned, total int) {
	reporter.unsent = &[2]int{scanned, total}
	if date.Now(ctx).Sub(reporter.lastSentAt) >= progressInterval {
		reporter.send(ctx)
	}
}

func (reporter *progressReporter) flush(ctx context.Context) error {
	if reporter.unsent != nil {
		reporter.send(ctx)
	}

	return reporter.err
}

func (reporter *progressReporter) send(ctx context.Context) {
	progress := map[string]any{"scanned": reporter.unsent[0], "total": reporter.unsent[1]}
	if err := broadcasting.SendToUser(ctx, reporter.owner, "library.scan_progressed", progress); err != nil && reporter.err == nil {
		reporter.err = err
	}

	reporter.lastSentAt = date.Now(ctx)
	reporter.unsent = nil
}
