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

func TestCountingDocumentsOfAnIndex(t *testing.T) {
	engine := NewBleve(t.TempDir())
	if count, err := engine.CountDocuments(t.Context(), songs.Name); count != 0 || err != nil {
		t.Fatalf("a missing index counts %d documents and %v, want 0", count, err)
	}

	documents := []search.Document{
		{Key: "1", Values: map[string]any{"title": "Clocks"}},
		{Key: "2", Values: map[string]any{"title": "Yellow"}},
	}
	if err := engine.Upsert(t.Context(), songs, documents); err != nil {
		t.Fatal(err)
	}

	if count, err := engine.CountDocuments(t.Context(), songs.Name); count != 2 || err != nil {
		t.Errorf("counted %d documents and %v, want 2", count, err)
	}
}
