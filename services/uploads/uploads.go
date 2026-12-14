// Package uploads turns the files users upload into songs of their own.
package uploads

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/zeebo/xxh3"
	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/library"
	"app/services/songstorage"
	"app/support"
	"app/values"
)

const (
	genericFailure    = "The file could not be processed."
	processingTime    = 10 * time.Minute
	sameFileWaitTime  = time.Minute
	stagedFilesFolder = "tmp"
)

// FailedError is an upload Koel took back, with a message the uploader may see.
type FailedError struct {
	Message string
}

func (err *FailedError) Error() string   { return err.Message }
func (err *FailedError) StatusCode() int { return http.StatusBadRequest }

// failureOf says why Koel can't use the file, and keeps any other cause for the logs.
func failureOf(ctx context.Context, cause error) error {
	if errors.Is(cause, library.ErrEmptyMediaFile) {
		return &FailedError{Message: "Empty file"}
	}

	// Causes with a status of their own, such as a missing row's 404, aren't reported.
	laravel.Report(ctx, &web.Error{Status: http.StatusInternalServerError, Err: cause})

	return &FailedError{Message: genericFailure}
}

// DuplicateError is an upload of a file the uploader already has, which waits for them to keep or discard it.
type DuplicateError struct {
	Upload models.DuplicateUpload
}

func (err *DuplicateError) Error() string {
	return "The file already exists in the uploader's library."
}

// Stage copies the file a request brought, which goes away with the request, to where a queued job finds it.
func Stage(ctx context.Context, path string) (string, error) {
	staged := services.From(ctx).Koel.ArtifactPath(filepath.Join(stagedFilesFolder, str.ULID()))
	if err := os.MkdirAll(filepath.Dir(staged), 0o755); err != nil {
		return "", err
	}

	destination, err := os.OpenFile(staged, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}

	return staged, support.CopyFileInto(destination, path)
}

// Unstage removes the copy once it's no longer needed.
func Unstage(ctx context.Context, staged string) {
	if err := os.Remove(staged); err != nil && !errors.Is(err, fs.ErrNotExist) {
		laravel.Report(ctx, err)
	}
}

// Handle stores the file under the name the uploader gave it and scans it into a song. A failure takes back both.
func Handle(ctx context.Context, path, name string, uploader models.User) (models.Song, error) {
	storage, err := songstorage.For(services.From(ctx).Koel.StorageDriver)
	if err != nil {
		return models.Song{}, err
	}

	if !preferencesOf(ctx, uploader).DetectDuplicateUploads {
		return store(ctx, storage, path, name, uploader)
	}

	hashes, err := hashesOf(path)
	if err != nil {
		return models.Song{}, err
	}

	var song models.Song
	lock := cache.Lock(support.CacheKey("upload", uploader.AuthIdentifier(), hashes[0]), processingTime)
	err = lock.BlockRun(ctx, sameFileWaitTime, func(ctx context.Context) error {
		existing, err := repositories.FindSongOfOwnerByHash(ctx, uploader, hashes)
		if err != nil {
			return err
		}

		if existing != nil {
			return storeDuplicate(ctx, storage, path, name, uploader, *existing)
		}

		song, err = store(ctx, storage, path, name, uploader)

		return err
	})

	return song, err
}

func store(ctx context.Context, storage songstorage.Storage, path, name string, uploader models.User) (models.Song, error) {
	location, err := storage.StoreUpload(ctx, path, name, uploader)
	if err != nil {
		return models.Song{}, uploadError(ctx, err)
	}

	song, err := scan(ctx, storage, location, name, uploader)
	if err != nil {
		takeBack(ctx, storage, location)

		return models.Song{}, failureOf(ctx, err)
	}

	announce(ctx, song, uploader)

	return song, nil
}

func storeDuplicate(ctx context.Context, storage songstorage.Storage, path, name string, uploader models.User, existing models.Song) error {
	location, err := storage.StoreUpload(ctx, path, name, uploader)
	if err != nil {
		return uploadError(ctx, err)
	}

	upload := models.DuplicateUpload{
		UserID:         uploader.ID,
		ExistingSongID: &existing.ID,
		Location:       location,
		Storage:        services.From(ctx).Koel.StorageDriver,
		FileName:       &name,
	}
	if err := model.Create(ctx, &upload); err != nil {
		takeBack(ctx, storage, location)

		return failureOf(ctx, err)
	}
	upload.ExistingSong = &existing

	return &DuplicateError{Upload: upload}
}

func uploadError(ctx context.Context, err error) error {
	if errors.Is(err, songstorage.ErrMediaPathNotSet) {
		return err
	}

	return failureOf(ctx, err)
}

// scan leaves neither a song nor empty albums and artists when it fails.
func scan(ctx context.Context, storage songstorage.Storage, location, name string, owner models.User) (models.Song, error) {
	path, cleanUp, err := storage.LocalFile(ctx, location)
	if err != nil {
		return models.Song{}, err
	}
	defer cleanUp()

	information, err := library.ReadUploadedFile(path, name)
	if err != nil {
		return models.Song{}, err
	}

	song, err := library.CreateOrUpdateSongFromScan(ctx, information, library.ScanConfiguration{
		Owner:                   owner,
		MakesPublic:             preferencesOf(ctx, owner).MakeUploadsPublic,
		ExtractsFolderStructure: true,
	})
	if err != nil {
		forgetSong(ctx, location, owner)
	}

	return song, err
}

// forgetSong and takeBack go on when the uploader is gone.
func forgetSong(ctx context.Context, location string, owner models.User) {
	if err := library.ForgetSongAt(context.WithoutCancel(ctx), location, owner); err != nil {
		laravel.Report(ctx, err)
	}
}

func takeBack(ctx context.Context, storage songstorage.Storage, location string) {
	if err := storage.Delete(context.WithoutCancel(ctx), location, false); err != nil {
		laravel.Report(ctx, err)
	}
}

// announce only reports its failures, since the song is there already.
func announce(ctx context.Context, song models.Song, uploader models.User) {
	ctx = context.WithoutCancel(ctx)

	if err := event.Dispatch(ctx, events.SongScanned{Song: song}); err != nil {
		laravel.Report(ctx, err)
	}

	if err := event.Dispatch(ctx, events.LibraryChanged{OrganizationIDs: []string{uploader.OrganizationID}}); err != nil {
		laravel.Report(ctx, err)
	}
}

func preferencesOf(ctx context.Context, user models.User) values.UserPreferences {
	return user.Preferences(services.From(ctx).Koel.DefaultTranscodeQuality())
}

// hashesOf is the hash scans store now, and the MD5 hash songs of older Koel versions still have.
func hashesOf(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	current, legacy := xxh3.New(), md5.New()
	if _, err := io.Copy(io.MultiWriter(current, legacy), file); err != nil {
		return nil, err
	}
	sum := current.Sum128().Bytes()

	return []string{hex.EncodeToString(sum[:]), hex.EncodeToString(legacy.Sum(nil))}, nil
}
