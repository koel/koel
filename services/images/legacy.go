package images

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/storage"

	"app/services"
)

const legacyDirectory = "img/storage"

// MoveLegacyImages moves the images from public/img/storage, where old versions of Koel kept them, onto the images
// disk and returns how many there were. Those it can't move stay.
func MoveLegacyImages(ctx context.Context) (int, error) {
	if isLegacyDirectoryInUse(ctx) {
		return 0, nil
	}

	directory := filepath.Join(config.From(ctx).App.BasePath, "public", filepath.FromSlash(legacyDirectory))
	root, err := filepath.EvalSymlinks(directory)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}

	if err != nil {
		return 0, err
	}

	names, folders, err := legacyImages(root)
	if err != nil {
		return 0, err
	}

	for _, name := range names {
		if err := moveLegacyImage(ctx, root, name); err != nil {
			return 0, err
		}
	}

	removeEmptyFolders(folders)
	removeBrokenLink(directory)

	return len(names), nil
}

// isLegacyDirectoryInUse reports whether IMAGE_STORAGE_DIR still keeps the images there.
func isLegacyDirectoryInUse(ctx context.Context) bool {
	koel := services.From(ctx).Koel
	directory := strings.Trim(koel.ImageDirectory(), "/")

	return koel.StoresImagesLocally() && strings.HasPrefix(directory+"/", legacyDirectory+"/")
}

// legacyImages returns the images' names in root and the folders there, root first. Hidden files aren't images, and
// folders that are links stay as they are.
func legacyImages(root string) (names, folders []string, err error) {
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		isHidden := path != root && strings.HasPrefix(entry.Name(), ".")

		if entry.IsDir() {
			if isHidden {
				return filepath.SkipDir
			}
			folders = append(folders, path)

			return nil
		}

		if isHidden || !isFile(path) {
			return nil
		}

		name, err := filepath.Rel(root, path)
		names = append(names, filepath.ToSlash(name))

		return err
	})

	return names, folders, err
}

// isFile follows links.
func isFile(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.Mode().IsRegular()
}

// removeEmptyFolders takes parents before their children. A folder that still holds something can't be removed, nor
// can a mounted one, and both may stay.
func removeEmptyFolders(folders []string) {
	for _, folder := range slices.Backward(folders) {
		_ = os.Remove(folder)
	}
}

func removeBrokenLink(path string) {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		_ = os.Remove(path)
	}
}

func moveLegacyImage(ctx context.Context, root, name string) error {
	path := filepath.Join(root, filepath.FromSlash(name))

	isMoved, err := storage.Use(disk).Exists(ctx, key(ctx, name))
	if err != nil {
		return err
	}

	if !isMoved {
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		if err := storage.Use(disk).Put(ctx, key(ctx, name), contents); err != nil {
			return err
		}
	}

	return os.Remove(path)
}
