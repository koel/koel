package console

import (
	"context"
	"flag"
	"log/slog"
	"path/filepath"
	"time"

	"go.laravel.com/console"

	"app/enums"
	"app/services"
	"app/services/library"
)

const (
	watchQuietPeriod       = 2 * time.Second
	mediaPathCheckInterval = 30 * time.Second
)

type Watch struct {
	owner   ownerFlag
	private bool
}

func (*Watch) Name() string { return "koel:watch" }
func (*Watch) Description() string {
	return "Watch the media folder and keep the library in step with its changes"
}
func (*Watch) LongRunning() bool { return true }

func (watch *Watch) Flags(flags *flag.FlagSet) {
	watch.owner = ownerFlag{}
	addOwnerFlags(flags, &watch.owner, &watch.private)
}

func (watch *Watch) Run(ctx context.Context, c *console.Console) error {
	koel := services.From(ctx).Koel
	if koel.StorageDriver != enums.LocalStorage {
		c.Error("This command only works with the local storage driver.")

		return console.Exit(invalid)
	}

	mediaPath, err := library.MediaPath(ctx)
	if err != nil {
		return err
	}

	if mediaPath == "" {
		c.Error("Media path hasn't been configured. Run koel:scan to set it up.")

		return console.Exit(invalid)
	}

	owner, err := resolveOwner(ctx, c, watch.owner.id)
	if err != nil {
		return err
	}

	config := library.ScanConfiguration{Owner: owner, MakesPublic: !watch.private, ExtractsFolderStructure: true}

	watcher, err := library.NewWatcher(watchQuietPeriod, koel.IgnoresDotFiles)
	if err != nil {
		return err
	}
	defer watcher.Close()

	watchedPath, err := filepath.EvalSymlinks(mediaPath)
	if err != nil {
		return err
	}

	if err := watcher.Watch(watchedPath); err != nil {
		return err
	}

	c.Infof("Watching %s for changes. Press Ctrl+C to stop.", mediaPath)

	changes := make(chan []library.WatchEvent)
	go func() {
		_ = watcher.Run(ctx, func(events []library.WatchEvent) {
			select {
			case changes <- events:
			case <-ctx.Done():
			}
		})
	}()

	mediaPathCheck := time.NewTicker(mediaPathCheckInterval)
	defer mediaPathCheck.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-mediaPathCheck.C:
			configuredPath, err := library.MediaPath(ctx)
			if err != nil {
				return err
			}

			if configuredPath == "" || configuredPath == mediaPath {
				continue
			}

			newWatchedPath, err := filepath.EvalSymlinks(configuredPath)
			if err != nil {
				slog.WarnContext(ctx, "The new media path can't be watched.", "error", err)

				continue
			}

			watcher.UnwatchAll()
			if err := watcher.Watch(newWatchedPath); err != nil {
				return err
			}

			mediaPath, watchedPath = configuredPath, newWatchedPath
			c.Infof("The media path changed. Watching %s now.", mediaPath)
		case events := <-changes:
			for _, record := range library.WatchRecords(events, mediaPath, watchedPath, koel.IgnoresDotFiles) {
				if err := library.ScanWatchRecord(ctx, record, config); err != nil {
					slog.ErrorContext(ctx, "Failed to apply a media folder change.", "path", record.Path, "error", err)
				}
			}
		}
	}
}
