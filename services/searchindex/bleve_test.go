package searchindex

import (
	"fmt"
	"path/filepath"
	"testing"

	"go.laravel.com/search"
	"golang.org/x/sync/errgroup"
)

var songs = &search.Index{
	Name:   "songs",
	Key:    search.Field{Column: "id"},
	Fields: []search.Field{{Column: "title", Match: search.Contains, Weight: 1}},
}

func TestSeveralProcessesShareAnIndexWithoutLosingWritesOrKeepingOldFiles(t *testing.T) {
	const processes, writesPerProcess = 4, 2 * maxSegments / 4

	folder := t.TempDir()
	var group errgroup.Group
	for process := range processes {
		group.Go(func() error {
			engine := NewBleve(folder)
			for write := range writesPerProcess {
				document := search.Document{Key: fmt.Sprint(process, "-", write), Values: map[string]any{"title": "Song"}}
				if err := engine.Upsert(t.Context(), songs, []search.Document{document}); err != nil {
					return err
				}

				if _, err := engine.Search(t.Context(), songs, search.Request{Terms: "song", Limit: 1}); err != nil {
					return err
				}
			}

			return nil
		})
	}
	if err := group.Wait(); err != nil {
		t.Fatal(err)
	}

	hits, err := NewBleve(folder).Search(t.Context(), songs, search.Request{Terms: "song", Limit: 1})
	if err != nil || hits.Total != processes*writesPerProcess {
		t.Errorf("found %d songs and %v, want %d", hits.Total, err, processes*writesPerProcess)
	}

	files, err := filepath.Glob(filepath.Join(folder, ownFolder, "songs", "store", "*.zap"))
	if err != nil || len(files) > maxSegments+10 {
		t.Errorf("the index keeps %d files: %v", len(files), err)
	}
}
