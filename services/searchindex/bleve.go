// Package searchindex keeps Koel's own search index, and Algolia's.
package searchindex

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/index/scorch"
	"github.com/blevesearch/bleve/v2/index/scorch/mergeplan"
	"github.com/gofrs/flock"
	"go.laravel.com/search"
)

const (
	// analysisVersion goes up whenever words.go splits text differently, so every index is built again.
	analysisVersion = 2

	lockTimeout       = 30 * time.Second
	lockRetryInterval = 5 * time.Millisecond
	maxSegments       = 20
)

var (
	fingerprintKey = []byte("koel fingerprint")
	builtKey       = []byte("koel built")
)

// Bleve keeps one index for each searchable model in a folder of its own, without a search service to run. Every process opens
// an index for one search or one batch of writes only, since an index open for writing is closed to everyone else.
type Bleve struct {
	folder string
}

func NewBleve(folder string) Bleve {
	return Bleve{folder: filepath.Join(folder, ownFolder)}
}

func (engine Bleve) Upsert(ctx context.Context, index *search.Index, documents []search.Document) error {
	return engine.write(ctx, index, func(stored bleve.Index) error {
		batch := stored.NewBatch()
		for _, document := range documents {
			if err := batch.Index(fmt.Sprint(document.Key), storedFieldsOf(index, document)); err != nil {
				return err
			}
		}

		return stored.Batch(batch)
	})
}

func (engine Bleve) Delete(ctx context.Context, index *search.Index, keys []any) error {
	return engine.write(ctx, index, func(stored bleve.Index) error {
		batch := stored.NewBatch()
		for _, key := range keys {
			batch.Delete(fmt.Sprint(key))
		}

		return stored.Batch(batch)
	})
}

func (engine Bleve) Search(ctx context.Context, index *search.Index, request search.Request) (search.Hits, error) {
	kept, err := filterQueryFor(request.Filters)
	if err != nil {
		return search.Hits{}, err
	}

	request.Filters = nil
	if err := supportsTextOnly(request); err != nil {
		return search.Hits{}, err
	}

	matches := bleve.NewBooleanQuery()
	matches.AddMust(queryFor(searchedFields(index, request), request.Terms))
	if kept != nil {
		matches.AddFilter(kept)
	}

	var hits search.Hits
	err = engine.read(ctx, index.Name, func(stored bleve.Index) error {
		found := bleve.NewSearchRequestOptions(matches, request.Limit, request.Offset, false)
		found.SortBy([]string{"-_score", "-_id"})

		result, err := stored.SearchInContext(ctx, found)
		if err != nil {
			return err
		}

		for _, hit := range result.Hits {
			hits.Keys = append(hits.Keys, hit.ID)
		}
		hits.Total = int(result.Total)

		return nil
	})

	return hits, err
}

// Flush leaves an index that was built marked so, since it's empty on purpose.
func (engine Bleve) Flush(ctx context.Context, index *search.Index) error {
	return engine.locked(ctx, index.Name, func() error {
		built := isBuilt(engine.pathOf(index.Name))

		stored, err := engine.recreate(index)
		if err != nil {
			return err
		}

		if built {
			err = stored.SetInternal(builtKey, builtKey)
		}

		return errors.Join(err, stored.Close())
	})
}

// Empty starts the index over, even when it can't be opened, and it counts as not built.
func (engine Bleve) Empty(ctx context.Context, index *search.Index) error {
	return engine.locked(ctx, index.Name, func() error {
		stored, err := engine.recreate(index)
		if err != nil {
			return err
		}

		return stored.Close()
	})
}

// SyncIndex empties an index that other fields or another way to split words made, or that can't be read.
func (engine Bleve) SyncIndex(ctx context.Context, index *search.Index) error {
	return engine.write(ctx, index, func(bleve.Index) error { return nil })
}

func (engine Bleve) DeleteIndex(ctx context.Context, name string) (bool, error) {
	existed := false
	err := engine.locked(ctx, name, func() error {
		var err error
		existed, err = deleteIndexFolder(engine.pathOf(name))

		return err
	})

	return existed, err
}

// IsBuilt reports whether every row went into the index since it was made.
func (engine Bleve) IsBuilt(ctx context.Context, name string) (bool, error) {
	built := false
	err := engine.read(ctx, name, func(stored bleve.Index) error {
		value, err := stored.GetInternal(builtKey)
		built = value != nil

		return err
	})

	return built, err
}

// CountDocuments is zero when there is no index.
func (engine Bleve) CountDocuments(ctx context.Context, name string) (uint64, error) {
	var count uint64
	err := engine.read(ctx, name, func(stored bleve.Index) error {
		var err error
		count, err = stored.DocCount()

		return err
	})

	return count, err
}

func (engine Bleve) MarkBuilt(ctx context.Context, name string) error {
	return engine.locked(ctx, name, func() error {
		stored, err := openIndex(engine.pathOf(name), nil)
		if err != nil {
			return err
		}

		return errors.Join(stored.SetInternal(builtKey, builtKey), stored.Close())
	})
}

// isReady only reads. An index that's corrupt isn't ready, and neither is one that other fields or another way to
// split words made.
func (engine Bleve) isReady(ctx context.Context, index *search.Index) (bool, error) {
	current, err := fingerprintOf(index)
	if err != nil {
		return false, err
	}

	ready := false
	err = engine.read(ctx, index.Name, func(stored bleve.Index) error {
		fingerprint, err := stored.GetInternal(fingerprintKey)
		if err != nil {
			return err
		}

		built, err := stored.GetInternal(builtKey)
		ready = built != nil && bytes.Equal(fingerprint, current)

		return err
	})
	if isCorrupt(err) {
		slog.WarnContext(ctx, "Starting a corrupt search index over", "index", index.Name, "error", err)

		return false, nil
	}

	return ready, err
}

func (engine Bleve) keysOf(ctx context.Context, name string) ([]string, error) {
	var keys []string
	err := engine.read(ctx, name, func(stored bleve.Index) (err error) {
		advanced, err := stored.Advanced()
		if err != nil {
			return err
		}

		reader, err := advanced.Reader()
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, reader.Close()) }()

		documents, err := reader.DocIDReaderAll()
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, documents.Close()) }()

		for {
			id, err := documents.Next()
			if id == nil || err != nil {
				return err
			}

			key, err := reader.ExternalID(id)
			if err != nil {
				return err
			}
			keys = append(keys, key)
		}
	})

	return keys, err
}

func isBuilt(path string) bool {
	stored, err := openReadOnly(path)
	if err != nil {
		return false
	}
	defer stored.Close()

	value, err := stored.GetInternal(builtKey)

	return err == nil && value != nil
}

func (engine Bleve) pathOf(name string) string {
	return filepath.Join(engine.folder, name)
}

// read does nothing when there is no index.
func (engine Bleve) read(ctx context.Context, name string, use func(stored bleve.Index) error) error {
	path := engine.pathOf(name)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	}

	lock, err := engine.acquire(ctx, name, (*flock.Flock).TryRLockContext)
	if err != nil {
		return err
	}
	defer lock.Unlock()

	stored, err := openReadOnly(path)
	if isMissing(err) {
		return nil
	}

	if err != nil {
		return err
	}

	return errors.Join(use(stored), stored.Close())
}

func (engine Bleve) write(ctx context.Context, index *search.Index, use func(stored bleve.Index) error) error {
	return engine.locked(ctx, index.Name, func() error {
		stored, err := engine.openOrRecreate(ctx, index)
		if err != nil {
			return err
		}

		return errors.Join(use(stored), mergeSegments(ctx, stored), stored.Close())
	})
}

// openOrRecreate starts the index over, empty, when its fields or words are split another way now, or it's corrupt.
func (engine Bleve) openOrRecreate(ctx context.Context, index *search.Index) (bleve.Index, error) {
	path := engine.pathOf(index.Name)

	stored, err := openIndex(path, nil)
	if isMissing(err) {
		return engine.recreate(index)
	}

	if isCorrupt(err) {
		slog.WarnContext(ctx, "Starting a corrupt search index over", "path", path, "error", err)

		return engine.recreate(index)
	}

	if err != nil {
		return nil, err
	}

	current, err := fingerprintOf(index)
	if err != nil {
		return nil, errors.Join(err, stored.Close())
	}

	if found, err := stored.GetInternal(fingerprintKey); err == nil && string(found) == string(current) {
		return stored, nil
	}

	if err := stored.Close(); err != nil {
		return nil, err
	}

	return engine.recreate(index)
}

func (engine Bleve) recreate(index *search.Index) (bleve.Index, error) {
	path := engine.pathOf(index.Name)
	if _, err := deleteIndexFolder(path); err != nil {
		return nil, err
	}

	indexMapping, err := mappingOf(index)
	if err != nil {
		return nil, err
	}

	fingerprint, err := fingerprintOf(index)
	if err != nil {
		return nil, err
	}

	if err := makeIndexFolder(path); err != nil {
		return nil, err
	}

	stored, err := bleve.NewUsing(path, indexMapping, scorch.Name, scorch.Name, nil)
	if err != nil {
		return nil, err
	}

	if err := stored.SetInternal(fingerprintKey, fingerprint); err != nil {
		return nil, errors.Join(err, stored.Close())
	}

	return stored, nil
}

func fingerprintOf(index *search.Index) ([]byte, error) {
	indexMapping, err := mappingOf(index)
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]any{"version": analysisVersion, "mapping": indexMapping}, json.Deterministic(true))
}

// mergeSegments does what bleve does in the background while an index stays open.
func mergeSegments(ctx context.Context, stored bleve.Index) error {
	advanced, err := stored.Advanced()
	if err != nil {
		return err
	}

	engine, ok := advanced.(*scorch.Scorch)
	if !ok {
		return nil
	}

	if segments, _ := engine.StatsMap()["num_root_filesegments"].(uint64); segments <= maxSegments {
		return nil
	}

	return engine.ForceMerge(ctx, new(mergeplan.DefaultMergePlanOptions))
}

// locked runs use while no other process or request has the index.
func (engine Bleve) locked(ctx context.Context, name string, use func() error) error {
	lock, err := engine.acquire(ctx, name, (*flock.Flock).TryLockContext)
	if err != nil {
		return err
	}
	defer lock.Unlock()

	return use()
}

type tryLock func(lock *flock.Flock, ctx context.Context, retryInterval time.Duration) (bool, error)

// acquire takes a lock on a file next to the index, which stays when the index is deleted and made again.
func (engine Bleve) acquire(ctx context.Context, name string, try tryLock) (*flock.Flock, error) {
	if err := os.MkdirAll(engine.folder, 0o755); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, lockTimeout)
	defer cancel()

	lock := flock.New(engine.pathOf(name)+".lock", flock.SetPermissions(0o644))
	if _, err := try(lock, ctx, lockRetryInterval); err != nil {
		return nil, fmt.Errorf("waiting for the search index %s: %w", name, err)
	}

	return lock, nil
}
