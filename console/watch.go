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
	"app/services/scanning"
)

type Watch struct {
	QuietPeriod            time.Duration
	MediaPathCheckInterval time.Duration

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

	mediaPath, err := findMediaPathToWatch(ctx, c)
	if err != nil {
		return err
	}

	owner, err := resolveOwner(ctx, c, watch.owner.id)
	if err != nil {
		return err
	}

	watcher, err := scanning.NewWatcher(watch.QuietPeriod, koel.IgnoresDotFiles)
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

	folder := &watchedMediaFolder{
		watcher:         watcher,
		mediaPath:       mediaPath,
		watchedPath:     watchedPath,
		ignoresDotFiles: koel.IgnoresDotFiles,
		config:          library.ScanConfiguration{Owner: owner, MakesPublic: !watch.private, ExtractsFolderStructure: true},
	}

	return folder.keepLibraryInStep(ctx, c, watch.MediaPathCheckInterval)
}

func findMediaPathToWatch(ctx context.Context, c *console.Console) (string, error) {
	mediaPath, err := library.MediaPath(ctx)
	if err != nil {
		return "", err
	}

	if mediaPath == "" {
		c.Error("Media path hasn't been configured. Run koel:scan to set it up.")

		return "", console.Exit(invalid)
	}

	return mediaPath, nil
}

type watchedMediaFolder struct {
	watcher         *scanning.Watcher
	mediaPath       string
	watchedPath     string
	ignoresDotFiles bool
	config          library.ScanConfiguration
}

func (folder *watchedMediaFolder) keepLibraryInStep(ctx context.Context, c *console.Console, mediaPathCheckInterval time.Duration) error {
	changes := folder.streamChanges(ctx)
	mediaPathCheck := time.NewTicker(mediaPathCheckInterval)
	defer mediaPathCheck.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-mediaPathCheck.C:
			if err := folder.followMediaPathSetting(ctx, c); err != nil {
				return err
			}
		case events := <-changes:
			folder.applyChanges(ctx, events)
		}
	}
}

func (folder *watchedMediaFolder) streamChanges(ctx context.Context) <-chan []scanning.WatchEvent {
	changes := make(chan []scanning.WatchEvent)
	go folder.watcher.Run(ctx, func(events []scanning.WatchEvent) {
		select {
		case changes <- events:
		case <-ctx.Done():
		}
	})

	return changes
}

func (folder *watchedMediaFolder) followMediaPathSetting(ctx context.Context, c *console.Console) error {
	configuredPath, err := library.MediaPath(ctx)
	if err != nil {
		return err
	}

	if configuredPath == "" || configuredPath == folder.mediaPath {
		return nil
	}

	newWatchedPath, err := filepath.EvalSymlinks(configuredPath)
	if err != nil {
		slog.WarnContext(ctx, "The new media path can't be watched.", "error", err)

		return nil
	}

	folder.watcher.UnwatchAll()
	if err := folder.watcher.Watch(newWatchedPath); err != nil {
		return err
	}

	folder.mediaPath, folder.watchedPath = configuredPath, newWatchedPath
	c.Infof("The media path changed. Watching %s now.", folder.mediaPath)

	return nil
}

func (folder *watchedMediaFolder) applyChanges(ctx context.Context, events []scanning.WatchEvent) {
	for _, record := range scanning.WatchRecords(events, folder.mediaPath, folder.watchedPath, folder.ignoresDotFiles) {
		if err := scanning.ScanWatchRecord(ctx, record, folder.config); err != nil {
			slog.ErrorContext(ctx, "Failed to apply a media folder change.", "path", record.Path, "error", err)
		}
	}
}
