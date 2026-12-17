package scanning

import (
	"io/fs"
	"path/filepath"
	"sync"

	"github.com/charlievieth/fastwalk"
)

// walkMediaTree visits every folder and file under root in parallel, following links without looping. Paths reached
// through a link are canonical, so they match what a scan stores.
func walkMediaTree(root string, ignoresDotFiles bool, visit func(path string, mode fs.FileMode)) error {
	root, err := canonicalPath(root)
	if err != nil {
		return err
	}

	var linkedDirectories sync.Map
	config := fastwalk.Config{Follow: true}

	return fastwalk.Walk(&config, root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if path == root {
				return err
			}

			return nil
		}

		mode, err := resolveEntryMode(path, entry)
		if err != nil {
			return nil
		}

		if path != root && ignoresDotFiles && isDotFile(entry.Name()) {
			if mode.IsDir() {
				return filepath.SkipDir
			}

			return nil
		}

		resolvedPath, err := resolveEntryPath(path, entry, mode, &linkedDirectories)
		if err != nil {
			return nil
		}

		visit(resolvedPath, mode)

		return nil
	})
}

func isLink(entry fs.DirEntry) bool {
	return entry.Type()&fs.ModeSymlink != 0
}

func resolveEntryMode(path string, entry fs.DirEntry) (fs.FileMode, error) {
	if !isLink(entry) {
		return entry.Type(), nil
	}

	info, err := fastwalk.StatDirEntry(path, entry)
	if err != nil {
		return 0, err
	}

	return info.Mode().Type(), nil
}

func resolveEntryPath(path string, entry fs.DirEntry, mode fs.FileMode, linkedDirectories *sync.Map) (string, error) {
	_, inLinkedDirectory := linkedDirectories.Load(filepath.Dir(path))
	if !isLink(entry) && !inLinkedDirectory {
		return path, nil
	}

	if mode.IsDir() {
		linkedDirectories.Store(path, true)
	}

	return canonicalPath(path)
}

func canonicalPath(path string) (string, error) {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}

	return filepath.Abs(real)
}
