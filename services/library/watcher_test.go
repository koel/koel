package library

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

const testQuietPeriod = 200 * time.Millisecond

func canonicalTempDir(t *testing.T) string {
	t.Helper()

	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	return folder
}

func watching(t *testing.T, root string) <-chan []WatchEvent {
	t.Helper()

	watcher, err := NewWatcher(testQuietPeriod, true)
	if err != nil {
		t.Fatal(err)
	}

	if err := watcher.Watch(root); err != nil {
		t.Fatal(err)
	}

	return runWatcher(t, watcher)
}

func runWatcher(t *testing.T, watcher *Watcher) <-chan []WatchEvent {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	batches := make(chan []WatchEvent, 16)
	finished := make(chan struct{})
	go func() {
		_ = watcher.Run(ctx, func(batch []WatchEvent) { batches <- batch })
		close(finished)
	}()

	t.Cleanup(func() {
		cancel()
		<-finished
		_ = watcher.Close()
	})

	return batches
}

func waitForPath(t *testing.T, batches <-chan []WatchEvent, path string) []WatchEvent {
	t.Helper()

	var events []WatchEvent
	deadline := time.After(5 * time.Second)
	for {
		select {
		case batch := <-batches:
			events = append(events, batch...)
			for _, event := range batch {
				if event.Path == path {
					return events
				}
			}
		case <-deadline:
			t.Fatalf("no event for %s, only %+v", path, events)
		}
	}
}

func TestAFolderCreatedAfterWatchingStartsIsWatched(t *testing.T) {
	root := canonicalTempDir(t)
	batches := watching(t, root)
	album := filepath.Join(root, "Album")
	mkdir(t, album)
	waitForPath(t, batches, album)

	song := filepath.Join(album, "song.mp3")
	touch(t, song)

	waitForPath(t, batches, song)
}

func TestAFolderBehindALinkIsWatched(t *testing.T) {
	root := canonicalTempDir(t)
	elsewhere := canonicalTempDir(t)
	if err := os.Symlink(elsewhere, filepath.Join(root, "Jazz")); err != nil {
		t.Fatal(err)
	}
	mkdir(t, filepath.Join(elsewhere, "Album"))
	batches := watching(t, root)
	song := filepath.Join(elsewhere, "Album", "song.mp3")

	touch(t, song)

	waitForPath(t, batches, song)
}

func TestAChangeIsReportedOnceItsPathIsQuiet(t *testing.T) {
	root := canonicalTempDir(t)
	batches := watching(t, root)
	song := filepath.Join(root, "song.mp3")
	written := time.Now()

	for range 5 {
		if err := os.WriteFile(song, []byte("audio"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	events := waitForPath(t, batches, song)

	if elapsed := time.Since(written); elapsed < testQuietPeriod {
		t.Errorf("the change was reported after %s, before the quiet period", elapsed)
	}

	reported := 0
	for _, event := range events {
		if event.Path == song {
			reported++
		}
	}

	if reported != 1 {
		t.Errorf("the path was reported %d times", reported)
	}
}

func TestWatchingAFileWatchesNothing(t *testing.T) {
	song := filepath.Join(canonicalTempDir(t), "song.mp3")
	touch(t, song)
	watcher, err := NewWatcher(testQuietPeriod, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = watcher.Close() })

	if err := watcher.Watch(song); err != nil {
		t.Errorf("watching a file failed: %v", err)
	}
}

func TestLosingTrackOfChangesAsksForARescan(t *testing.T) {
	watcher, err := NewWatcher(testQuietPeriod, true)
	if err != nil {
		t.Fatal(err)
	}
	failures := make(chan error)
	watcher.notifier.Errors = failures
	batches := runWatcher(t, watcher)

	failures <- fsnotify.ErrEventOverflow

	events := waitForPath(t, batches, "")
	if len(events) != 1 || !events[0].Rescan {
		t.Errorf("the events are %+v", events)
	}
}
