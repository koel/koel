package feature_test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	frameworkconsole "go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/console"
	"app/events"
	"app/models"
)

// runningWatch is koel:watch at work until the test ends.
type runningWatch struct {
	*laraveltest.Client
	t        *testing.T
	messages chan string
	changes  chan struct{}
	ended    chan error
}

type messageWriter chan<- string

func (messages messageWriter) Write(message []byte) (int, error) {
	messages <- string(message)

	return len(message), nil
}

func watchMediaFolder(t *testing.T, folder string) *runningWatch {
	t.Helper()

	watch := &runningWatch{t: t, messages: make(chan string, 16), changes: make(chan struct{}, 1), ended: make(chan error, 1)}
	hearChanges := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = append(options.Listeners, laravel.Listen(func(context.Context, events.LibraryChanged) error {
			select {
			case watch.changes <- struct{}{}:
			default:
			}

			return nil
		}))
	})
	watch.Client = newLibraryClient(t, hearChanges)
	configureMediaPath(t, watch.Client, folder)

	command := &console.Watch{QuietPeriod: 20 * time.Millisecond, MediaPathCheckInterval: 20 * time.Millisecond}
	ctx := db.Concurrent(watch.Context())
	go func() {
		watch.ended <- command.Run(ctx, frameworkconsole.New(nil, io.Discard, messageWriter(watch.messages)))
		close(watch.ended)
	}()
	t.Cleanup(func() {
		for range watch.ended {
		}
	})

	watch.waitForMessage("Watching " + folder)

	return watch
}

func (watch *runningWatch) waitForMessage(text string) {
	watch.t.Helper()

	said := ""
	for deadline := time.After(longestWait); !strings.Contains(said, text); {
		select {
		case message := <-watch.messages:
			said += message
		case err := <-watch.ended:
			watch.t.Fatalf("the command ended with %v", err)
		case <-deadline:
			watch.t.Fatalf("the command said %q, not %q", said, text)
		}
	}
}

func (watch *runningWatch) waitForSongs(want ...string) {
	watch.t.Helper()

	var paths []string
	for deadline := time.After(longestWait); ; {
		select {
		case <-watch.changes:
			var err error
			if paths, err = model.Query[models.Song]().OrderBy("path").Pluck[string](watch.Context(), "path"); err != nil {
				watch.t.Fatal(err)
			}
			if strings.Join(paths, "\n") == strings.Join(want, "\n") {
				return
			}
		case err := <-watch.ended:
			watch.t.Fatalf("the command ended with %v", err)
		case <-deadline:
			watch.t.Fatalf("the library has %v, not %v", paths, want)
		}
	}
}

func moveSongTo(t *testing.T, path string) {
	t.Helper()

	whole := filepath.Join(t.TempDir(), "whole.mp3")
	copyFile(t, mediaFile(t, "blank.mp3"), whole)
	if err := os.Rename(whole, path); err != nil {
		t.Fatal(err)
	}
}

func TestWatchingKeepsTheLibraryInStepWithTheFiles(t *testing.T) {
	folder := tempFolder(t)
	watch := watchMediaFolder(t, folder)
	song := filepath.Join(folder, "song.mp3")

	moveSongTo(t, song)
	watch.waitForSongs(song)

	if err := os.Remove(song); err != nil {
		t.Fatal(err)
	}
	watch.waitForSongs()
}

func TestWatchingFollowsTheMediaPath(t *testing.T) {
	before, after := tempFolder(t), tempFolder(t)
	watch := watchMediaFolder(t, before)

	configureMediaPath(t, watch.Client, after)
	watch.waitForMessage("Watching " + after)

	moveSongTo(t, filepath.Join(before, "old.mp3"))
	song := filepath.Join(after, "new.mp3")
	moveSongTo(t, song)
	watch.waitForSongs(song)
}
