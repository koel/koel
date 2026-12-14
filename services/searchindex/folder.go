package searchindex

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/blevesearch/bleve/v2"
	bolt "go.etcd.io/bbolt/errors"
)

const (
	// ownFolder is new whenever the fields are, since the version before an update may still use its own indexes.
	ownFolder = "koel-go-2"
	// ownershipMark is the file that makes a folder Koel's to delete.
	ownershipMark = ".koel-go-index"
	metaFile      = "index_meta.json"
)

// deleteIndexFolder refuses a folder without the mark, and deletes the mark last, so it can go on after a crash.
func deleteIndexFolder(path string) (bool, error) {
	entries, err := os.ReadDir(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	mark := filepath.Join(path, ownershipMark)
	if _, err := os.Stat(mark); err != nil && len(entries) > 0 {
		return false, fmt.Errorf("the folder %s isn't deleted, since it isn't Koel's search index: %w", path, err)
	}

	for _, entry := range entries {
		if entry.Name() == ownershipMark {
			continue
		}

		if err := os.RemoveAll(filepath.Join(path, entry.Name())); err != nil {
			return false, err
		}
	}

	if err := os.Remove(mark); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}

	return true, os.Remove(path)
}

func makeIndexFolder(path string) error {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(path, ownershipMark), nil, 0o644)
}

// openIndex reports an index that was never finished as one that doesn't exist.
func openIndex(path string, settings map[string]any) (bleve.Index, error) {
	if _, err := os.Stat(filepath.Join(path, metaFile)); errors.Is(err, fs.ErrNotExist) {
		return nil, bleve.ErrorIndexPathDoesNotExist
	}

	stored, err := bleve.OpenUsing(path, settings)
	if err != nil && !isMissing(err) {
		return nil, fmt.Errorf("opening the search index %s, which koel:search:import can build again: %w", path, err)
	}

	return stored, err
}

func openReadOnly(path string) (bleve.Index, error) {
	return openIndex(path, map[string]any{"read_only": true})
}

func isMissing(err error) bool {
	return errors.Is(err, bleve.ErrorIndexPathDoesNotExist)
}

// isCorrupt leaves out every failure that may pass, such as too many open files.
func isCorrupt(err error) bool {
	for _, corruption := range []error{
		bleve.ErrorIndexMetaCorrupt, bleve.ErrorUnknownIndexType, bolt.ErrInvalid, bolt.ErrVersionMismatch, bolt.ErrChecksum,
	} {
		if errors.Is(err, corruption) {
			return true
		}
	}

	return false
}
