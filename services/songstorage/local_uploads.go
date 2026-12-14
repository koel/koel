package songstorage

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/library"
	"app/support"
)

const (
	longestFileName = 255
	prefixLength    = 6
	longestName     = longestFileName - prefixLength - len("_")
	namingAttempts  = 10
)

var (
	ErrMediaPathNotSet = &web.Error{Status: http.StatusForbidden, Message: "The media path is not set."}
	ErrDriveMissing    = &web.Error{
		Status:  http.StatusForbidden,
		Message: "The media folder is missing or empty, while the library still has songs in it. Is its drive mounted?",
	}
)

// StoreUpload puts the file in the uploader's own folder under the media path. The media path itself must be there
// already: making it would leave an upload where a missing drive belongs, and the next scan would take the library
// for everything else. For the same reason, it can't be the empty folder a drive is mounted on.
func (Local) StoreUpload(ctx context.Context, localPath, name string, uploader models.User) (string, error) {
	mediaPath, err := availableMediaPath(ctx)
	if err != nil {
		return "", err
	}

	folder := filepath.Join(mediaPath, models.UploadsFolderNameOf(uploader))
	if err := os.Mkdir(folder, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}

	file, err := createNewFile(ctx, folder, safeFileName(name, longestName))
	if err != nil {
		return "", err
	}

	return file.Name(), support.CopyFileInto(file, localPath)
}

// RequireMediaFolder fails when the storage keeps uploads in the media folder, and StoreUpload would refuse them there.
func RequireMediaFolder(ctx context.Context, storage enums.SongStorageType) error {
	if storage != enums.LocalStorage {
		return nil
	}

	_, err := availableMediaPath(ctx)

	return err
}

func availableMediaPath(ctx context.Context) (string, error) {
	mediaPath, err := library.MediaPath(ctx)
	if err != nil {
		return "", err
	}

	if mediaPath == "" {
		return "", ErrMediaPathNotSet
	}

	return mediaPath, requireDrive(ctx, mediaPath)
}

func requireDrive(ctx context.Context, mediaPath string) error {
	entries, readErr := os.ReadDir(mediaPath)
	if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
		return readErr
	}

	if slices.ContainsFunc(entries, func(entry fs.DirEntry) bool { return !strings.HasPrefix(entry.Name(), ".") }) {
		return nil
	}

	hasSongs, err := repositories.HasLocalSongsUnderDirectory(ctx, mediaPath)
	if err != nil {
		return err
	}

	if hasSongs {
		return ErrDriveMissing
	}

	return readErr
}

// createNewFile never opens a file that exists, so uploads of the same name at the same moment don't overwrite each
// other: all but the first get a random prefix. The file's path stays claimed.
func createNewFile(ctx context.Context, folder, name string) (*os.File, error) {
	candidate := name
	for range namingAttempts {
		file, err := createClaimedFile(ctx, filepath.Join(folder, candidate))
		if !errors.Is(err, fs.ErrExist) {
			return file, err
		}

		candidate = strings.ToLower(str.Random(prefixLength)) + "_" + name
	}

	return nil, fmt.Errorf("songstorage: no free name for %s in %s", name, folder)
}

// createClaimedFile claims the path first, since a scan may see the file as soon as it's there.
func createClaimedFile(ctx context.Context, path string) (*os.File, error) {
	claimed, err := library.ClaimUploadPath(ctx, path)
	if err != nil {
		return nil, err
	}

	if !claimed {
		return nil, fs.ErrExist
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, errors.Join(err, library.ReleaseUploadPath(ctx, path))
	}

	return file, nil
}

// safeFileName keeps the name the browser gave, without folders and control characters, in no more bytes than the
// longest.
func safeFileName(name string, longest int) string {
	name = strings.ToValidUTF8(name[strings.LastIndexAny(name, `/\`)+1:], "")
	name = strings.Map(func(character rune) rune {
		if unicode.IsControl(character) {
			return -1
		}

		return character
	}, name)
	if strings.Trim(name, ". ") == "" {
		return str.ULID()
	}

	extension := filepath.Ext(name)
	if len(extension) > longest/2 {
		extension = ""
	}

	return truncate(strings.TrimSuffix(name, extension), longest-len(extension)) + extension
}

func truncate(text string, size int) string {
	if len(text) <= size {
		return text
	}

	for !utf8.RuneStart(text[size]) {
		size--
	}

	return text[:size]
}
