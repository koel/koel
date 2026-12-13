package library

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Watcher reports each changed path once it has been quiet for a while, so a file still being copied is reported
// once it's complete. fsnotify watches one folder at a time, so the watcher adds each subfolder, including the ones
// that appear later and the ones behind links.
type Watcher struct {
	notifier        *fsnotify.Watcher
	quietPeriod     time.Duration
	ignoresDotFiles bool
}

type pendingChange struct {
	op       fsnotify.Op
	rescan   bool
	lastSeen time.Time
}

type pendingChanges map[string]*pendingChange

func NewWatcher(quietPeriod time.Duration, ignoresDotFiles bool) (*Watcher, error) {
	notifier, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &Watcher{notifier: notifier, quietPeriod: quietPeriod, ignoresDotFiles: ignoresDotFiles}, nil
}

func (watcher *Watcher) Close() error {
	return watcher.notifier.Close()
}

// Watch watches the folder and every folder under it. Running out of watches fails, since the library would then be
// watched only in part.
func (watcher *Watcher) Watch(root string) error {
	if stat, err := os.Stat(root); err != nil || !stat.IsDir() {
		return err
	}

	var failures []error
	var failed sync.Mutex

	err := walkMediaTree(root, watcher.ignoresDotFiles, func(path string, mode fs.FileMode) {
		if !mode.IsDir() {
			return
		}

		if err := watcher.notifier.Add(path); err != nil {
			failed.Lock()
			failures = append(failures, err)
			failed.Unlock()
		}
	})
	if err != nil {
		return err
	}

	for _, failure := range failures {
		if errors.Is(failure, syscall.ENOSPC) || errors.Is(failure, syscall.EMFILE) {
			return failure
		}
	}

	if len(failures) > 0 {
		slog.Warn("Some media folders can't be watched.", "count", len(failures), "error", failures[0])
	}

	return nil
}

func (watcher *Watcher) UnwatchAll() {
	for _, path := range watcher.notifier.WatchList() {
		_ = watcher.notifier.Remove(path)
	}
}

// Run hands the paths that have been quiet for the quiet period to handle, until ctx ends.
func (watcher *Watcher) Run(ctx context.Context, handle func([]WatchEvent)) error {
	pending := pendingChanges{}
	ticker := time.NewTicker(watcher.quietPeriod / 2)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case change, open := <-watcher.notifier.Events:
			if !open {
				return nil
			}

			watcher.watchCreatedFolder(ctx, change)
			pending.note(change.Name, change.Op, false)
		case err, open := <-watcher.notifier.Errors:
			if !open {
				return nil
			}

			if errors.Is(err, fsnotify.ErrEventOverflow) {
				pending.note("", 0, true)
			} else {
				slog.WarnContext(ctx, "The media folder watcher reported an error.", "error", err)
			}
		case now := <-ticker.C:
			if batch := pending.takeQuietChanges(now, watcher.quietPeriod); len(batch) > 0 {
				handle(batch)
			}
		}
	}
}

func (watcher *Watcher) watchCreatedFolder(ctx context.Context, change fsnotify.Event) {
	if !change.Has(fsnotify.Create) || watcher.ignoresDotFiles && isDotFile(filepath.Base(change.Name)) {
		return
	}

	if err := watcher.Watch(change.Name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.WarnContext(ctx, "A new media folder can't be watched.", "path", change.Name, "error", err)
	}
}

func (pending pendingChanges) note(path string, op fsnotify.Op, rescan bool) {
	change, seen := pending[path]
	if !seen {
		change = &pendingChange{}
		pending[path] = change
	}

	change.op |= op
	change.rescan = change.rescan || rescan
	change.lastSeen = time.Now()
}

func (pending pendingChanges) takeQuietChanges(now time.Time, quietPeriod time.Duration) []WatchEvent {
	var batch []WatchEvent
	for path, change := range pending {
		if now.Sub(change.lastSeen) < quietPeriod {
			continue
		}

		batch = append(batch, WatchEvent{Path: path, Op: change.op, Rescan: change.rescan})
		delete(pending, path)
	}

	return batch
}
