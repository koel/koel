package library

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

		mode := entry.Type()
		isLink := mode&fs.ModeSymlink != 0
		if isLink {
			info, err := fastwalk.StatDirEntry(path, entry)
			if err != nil {
				return nil
			}

			mode = info.Mode().Type()
		}

		if path != root && ignoresDotFiles && isDotFile(entry.Name()) {
			if mode.IsDir() {
				return filepath.SkipDir
			}

			return nil
		}

		_, inLinkedDirectory := linkedDirectories.Load(filepath.Dir(path))
		if isLink || inLinkedDirectory {
			if mode.IsDir() {
				linkedDirectories.Store(path, true)
			}

			if path, err = canonicalPath(path); err != nil {
				return nil
			}
		}

		visit(path, mode)

		return nil
	})
}

func canonicalPath(path string) (string, error) {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}

	return filepath.Abs(real)
}
