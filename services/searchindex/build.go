package searchindex

import (
	"context"
	"errors"
	"slices"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/search"

	koelconfig "app/config"
	"app/models"
	"app/services"
)

const (
	buildLockName = "search index build"
	// buildLockLifetime is how long one chunk of rows may take.
	buildLockLifetime = 10 * time.Minute
	rowsPerQuery      = 500
)

// BuildTick is the name of the tick that builds missing indexes.
const BuildTick = "build-search-index"

// BuildMissingIndexes has the server and each queue worker look for an index to build. Commands that end soon don't,
// so none leaves a build half done.
func BuildMissingIndexes() laravel.Tick {
	return laravel.Tick{
		Name:        BuildTick,
		Every:       30 * time.Second,
		Immediately: true,
		When:        func(host laravel.Host) bool { return host.IsServer() || host.IsWorker() },
		Run:         new(indexKeeper).buildMissingIndexes,
	}
}

// NewBleveFromConfig keeps the indexes under storage/search, unless SEARCH_INDEX_PATH names another folder.
func NewBleveFromConfig(app config.App, settings koelconfig.Search) Bleve {
	if settings.IndexPath != "" {
		return NewBleve(settings.IndexPath)
	}

	return NewBleve(app.StoragePath("search"))
}

// ImportAll fills the index of every searchable model. Koel's own indexes start over from nothing, after another
// process's build, which whenWaiting hears of.
func ImportAll(ctx context.Context, whenWaiting func()) error {
	if config.From(ctx).Search.Engine == koelconfig.Bleve {
		lock := cache.Lock(buildLockName, buildLockLifetime)
		build := func(ctx context.Context) error {
			build, err := newIndexBuild(ctx, lock)
			if err != nil {
				return err
			}

			return build.run(ctx, staleIndexes{missing: build.indexes})
		}

		if ran, err := lock.Run(ctx, build); ran || err != nil {
			return err
		}
		whenWaiting()

		return lock.BlockRun(ctx, buildLockLifetime, build)
	}

	return errors.Join(
		search.Sync(ctx, model.Query[models.Song]()),
		search.Sync(ctx, model.Query[models.Album]()),
		search.Sync(ctx, model.Query[models.Artist]()),
		search.Sync(ctx, model.Query[models.Podcast]()),
		search.Sync(ctx, model.Query[models.RadioStation]()),
	)
}

// indexKeeper compares the library with the indexes once in a process, since only while this version of Koel doesn't
// run can another change the library without them.
type indexKeeper struct{ comparedLibrary bool }

// buildMissingIndexes leaves the indexes to the process that's building them already. A build that failed is tried
// again at the next tick, and until it's done, a search finds what's in the index so far. An index that's only behind
// the library is never emptied.
func (keeper *indexKeeper) buildMissingIndexes(ctx context.Context) error {
	if config.From(ctx).Search.Engine != koelconfig.Bleve {
		return nil
	}

	lock := cache.Lock(buildLockName, buildLockLifetime)
	build, err := newIndexBuild(ctx, lock)
	if err != nil {
		return err
	}

	stale, err := keeper.staleIndexes(ctx, build)
	if err != nil {
		return err
	}

	if stale.isEmpty() {
		keeper.comparedLibrary = true

		return build.recordLibraryStates(ctx)
	}

	ran, err := lock.Run(ctx, func(ctx context.Context) error {
		stale, err := keeper.staleIndexes(ctx, build)
		if err != nil {
			return err
		}

		return build.run(ctx, stale)
	})
	if ran && err == nil {
		keeper.comparedLibrary = true
	}

	return err
}

// staleIndexes are the indexes to build from nothing, and those that are complete but may be behind the library.
type staleIndexes struct{ missing, behind []modelIndex }

func (stale staleIndexes) isEmpty() bool { return len(stale.missing)+len(stale.behind) == 0 }

func (keeper *indexKeeper) staleIndexes(ctx context.Context, build *indexBuild) (staleIndexes, error) {
	var stale staleIndexes
	for _, index := range build.indexes {
		ready, err := build.engine.isReady(ctx, index.Index)
		if err != nil {
			return stale, err
		}

		if !ready {
			stale.missing = append(stale.missing, index)

			continue
		}

		if keeper.comparedLibrary {
			continue
		}

		holdsLibrary, err := build.holdsLibrary(ctx, index)
		if err != nil {
			return stale, err
		}

		if !holdsLibrary {
			stale.behind = append(stale.behind, index)
		}
	}

	return stale, nil
}

type modelIndex struct {
	*search.Index
	modelName string
	rows      indexedRows
}

// indexBuild writes to the indexes itself, even when Koel queues the syncing of single rows.
type indexBuild struct {
	engine   Bleve
	searcher *search.Searcher
	indexes  []modelIndex
}

func newIndexBuild(ctx context.Context, lock *cache.AtomicLock) (*indexBuild, error) {
	cfg := config.From(ctx)
	engine := NewBleveFromConfig(cfg.App, services.From(ctx).Search)

	searcher, err := searcherWith(cfg, indexBuilder{Bleve: engine, lock: lock})
	if err != nil {
		return nil, err
	}

	indexes, err := listIndexes(ctx, cfg)

	return &indexBuild{engine: engine, searcher: searcher, indexes: indexes}, err
}

func searcherWith(cfg *config.Config, engine search.Engine) (*search.Searcher, error) {
	return search.New(search.Config{
		Models:  models.Searchable,
		Engine:  koelconfig.Bleve,
		Engines: map[string]search.Engine{koelconfig.Bleve: engine},
		Prefix:  cfg.Search.Prefix,
	})
}

func listIndexes(ctx context.Context, cfg *config.Config) ([]modelIndex, error) {
	lister := new(indexLister)
	searcher, err := searcherWith(cfg, lister)
	if err != nil {
		return nil, err
	}

	synced, err := searcher.SyncIndexes(ctx)
	indexes := make([]modelIndex, len(synced))
	for i, index := range synced {
		rows, err := indexedRowsOf(index.Model)
		if err != nil {
			return nil, err
		}

		indexes[i] = modelIndex{Index: lister.indexes[i], modelName: index.Model, rows: rows}
	}

	return indexes, err
}

// indexLister hears what each index holds, and writes nothing.
type indexLister struct {
	search.Discard
	indexes []*search.Index
}

func (lister *indexLister) SyncIndex(_ context.Context, index *search.Index) error {
	lister.indexes = append(lister.indexes, index)

	return nil
}

func (build *indexBuild) run(ctx context.Context, stale staleIndexes) error {
	for _, index := range stale.missing {
		if err := build.buildIndex(ctx, index); err != nil {
			return err
		}
	}

	for _, index := range stale.behind {
		if err := build.catchUpIndex(ctx, index); err != nil {
			return err
		}
	}

	return nil
}

func (build *indexBuild) buildIndex(ctx context.Context, index modelIndex) error {
	state, err := index.rows.state(ctx)
	if err != nil {
		return err
	}

	if err := build.engine.Empty(ctx, index.Index); err != nil {
		return err
	}

	if _, err := build.searcher.Import(ctx, index.modelName, false); err != nil {
		return err
	}

	if err := build.engine.MarkBuilt(ctx, index.Name); err != nil {
		return err
	}

	return build.engine.recordLibraryState(ctx, index.Name, state)
}

// catchUpIndex writes over the index while searches go on finding what it holds.
func (build *indexBuild) catchUpIndex(ctx context.Context, index modelIndex) error {
	state, err := index.rows.state(ctx)
	if err != nil {
		return err
	}

	if _, err := build.searcher.Import(ctx, index.modelName, false); err != nil {
		return err
	}

	if err := build.deleteMissingRows(ctx, index); err != nil {
		return err
	}

	return build.engine.recordLibraryState(ctx, index.Name, state)
}

func (build *indexBuild) deleteMissingRows(ctx context.Context, index modelIndex) error {
	indexed, err := build.engine.keysOf(ctx, index.Name)
	if err != nil {
		return err
	}

	for ids := range slices.Chunk(indexed, rowsPerQuery) {
		existing, err := index.rows.existingIDs(ctx, ids)
		if err != nil {
			return err
		}

		exists := make(map[string]bool, len(existing))
		for _, id := range existing {
			exists[id] = true
		}

		var missing []any
		for _, id := range ids {
			if !exists[id] {
				missing = append(missing, id)
			}
		}

		if len(missing) == 0 {
			continue
		}

		if err := build.engine.Delete(ctx, index.Index, missing); err != nil {
			return err
		}
	}

	return nil
}

func (build *indexBuild) holdsLibrary(ctx context.Context, index modelIndex) (bool, error) {
	recorded, err := build.engine.recordedLibraryState(index.Name)
	if err != nil {
		return false, err
	}

	state, err := index.rows.state(ctx)

	return state.equals(recorded.libraryState), err
}

// recordLibraryStates reads the library only after Koel wrote to an index.
func (build *indexBuild) recordLibraryStates(ctx context.Context) error {
	for _, index := range build.indexes {
		recorded, err := build.engine.recordedLibraryState(index.Name)
		if err != nil {
			return err
		}

		written, err := build.engine.wasWrittenSince(index.Name, recorded)
		if err != nil {
			return err
		}

		if !written {
			continue
		}

		state, err := index.rows.state(ctx)
		if err != nil {
			return err
		}

		if err := build.engine.recordLibraryState(ctx, index.Name, state); err != nil {
			return err
		}
	}

	return nil
}

// indexBuilder keeps the lock of a build that takes longer than the lock lives.
type indexBuilder struct {
	Bleve
	lock *cache.AtomicLock
}

func (builder indexBuilder) Upsert(ctx context.Context, index *search.Index, documents []search.Document) error {
	if _, err := builder.lock.Refresh(ctx); err != nil {
		return err
	}

	return builder.Bleve.Upsert(ctx, index, documents)
}
