package searchindex

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"go.laravel.com/model"

	"app/models"
)

const libraryStateFile = "library.json"

// libraryState tells whether a model's rows changed while another version of Koel, which doesn't write to this index,
// ran on the same database.
type libraryState struct {
	Rows      int        `json:"rows"`
	UpdatedAt *time.Time `json:"updated_at"`
}

func (state libraryState) equals(other libraryState) bool {
	if state.UpdatedAt == nil || other.UpdatedAt == nil {
		return state.Rows == other.Rows && state.UpdatedAt == other.UpdatedAt
	}

	return state.Rows == other.Rows && state.UpdatedAt.Equal(*other.UpdatedAt)
}

// recordedState is the library as it was when the index was written to last.
type recordedState struct {
	libraryState
	IndexWrittenAt time.Time `json:"index_written_at"`
}

// indexedRows reads the rows a model's index is made of.
type indexedRows struct {
	state       func(ctx context.Context) (libraryState, error)
	existingIDs func(ctx context.Context, ids []string) ([]string, error)
}

func indexedRowsOf(modelName string) (indexedRows, error) {
	switch modelName {
	case "models.Song":
		return rowsOf[models.Song](), nil
	case "models.Album":
		return rowsOf[models.Album](), nil
	case "models.Artist":
		return rowsOf(models.Artist{}.SearchIndexed), nil
	case "models.Podcast":
		return rowsOf[models.Podcast](), nil
	case "models.RadioStation":
		return rowsOf[models.RadioStation](), nil
	default:
		return indexedRows{}, fmt.Errorf("the model %s has no search index", modelName)
	}
}

func rowsOf[T any](scopes ...func(*model.Builder[T]) *model.Builder[T]) indexedRows {
	return indexedRows{
		state: stateOfRows[T],
		existingIDs: func(ctx context.Context, ids []string) ([]string, error) {
			rows := model.Query[T]().WhereIn("id", ids)
			for _, scope := range scopes {
				rows = rows.Scope(scope)
			}

			return rows.Pluck[string](ctx, "id")
		},
	}
}

func stateOfRows[T any](ctx context.Context) (libraryState, error) {
	rows, err := model.Query[T]().Count(ctx)
	if err != nil {
		return libraryState{}, err
	}

	updatedAt, err := model.Query[T]().Max[*time.Time](ctx, "updated_at")

	return libraryState{Rows: rows, UpdatedAt: updatedAt}, err
}

// wasWrittenSince reports whether the index was written to after the state was recorded, by Koel itself.
func (engine Bleve) wasWrittenSince(name string, recorded recordedState) (bool, error) {
	writtenAt, err := engine.writtenAt(name)

	return !writtenAt.Equal(recorded.IndexWrittenAt), err
}

func (engine Bleve) writtenAt(name string) (time.Time, error) {
	info, err := os.Stat(filepath.Join(engine.pathOf(name), "store", "root.bolt"))
	if err != nil {
		return time.Time{}, err
	}

	return info.ModTime(), nil
}

// recordedLibraryState is empty when there is none, or it can't be read.
func (engine Bleve) recordedLibraryState(name string) (recordedState, error) {
	content, err := os.ReadFile(engine.libraryStatePath(name))
	if errors.Is(err, fs.ErrNotExist) {
		return recordedState{}, nil
	}

	if err != nil {
		return recordedState{}, err
	}

	var recorded recordedState
	if json.Unmarshal(content, &recorded) != nil {
		return recordedState{}, nil
	}

	return recorded, nil
}

func (engine Bleve) recordLibraryState(ctx context.Context, name string, state libraryState) error {
	return engine.locked(ctx, name, func() error {
		writtenAt, err := engine.writtenAt(name)
		if err != nil {
			return err
		}

		content, err := json.Marshal(recordedState{libraryState: state, IndexWrittenAt: writtenAt})
		if err != nil {
			return err
		}

		return os.WriteFile(engine.libraryStatePath(name), content, 0o644)
	})
}

func (engine Bleve) libraryStatePath(name string) string {
	return filepath.Join(engine.pathOf(name), libraryStateFile)
}
