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
	"slices"
	"time"

	"github.com/zeebo/xxh3"
	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/enums"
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
	genericFailure   = "The file could not be processed."
	processingTime   = 10 * time.Minute
	sameFileWaitTime = time.Minute
)

// FailedError is an upload Koel took back, with a message the uploader may see.
type FailedError struct {
	Message string
}

func (err *FailedError) Error() string   { return err.Message }
func (err *FailedError) StatusCode() int { return http.StatusBadRequest }

// failureOf says why Koel can't use the file, and keeps any cause but a FailedError for the logs.
func failureOf(ctx context.Context, cause error) error {
	if errors.Is(cause, library.ErrEmptyMediaFile) {
		return &FailedError{Message: "Empty file"}
	}

	if failed, ok := errors.AsType[*FailedError](cause); ok {
		return failed
	}

	report(ctx, cause)

	return &FailedError{Message: genericFailure}
}

// report also logs causes with a status of their own, such as a missing row's 404, which the framework leaves out.
func report(ctx context.Context, cause error) {
	laravel.Report(ctx, &web.Error{Status: http.StatusInternalServerError, Err: cause})
}

// DuplicateError is an upload of a file the uploader already has, which waits for them to keep or discard it.
type DuplicateError struct {
	Upload models.DuplicateUpload
}

func (err *DuplicateError) Error() string {
	return "The file already exists in the uploader's library."
}

// RequireMediaFolder refuses an upload before it goes on the queue, where the uploader wouldn't hear why it failed.
func RequireMediaFolder(ctx context.Context) error {
	storageType := services.From(ctx).Koel.StorageDriver.UploadStorage()
	if err := songstorage.RequireMediaFolder(ctx, storageType); err != nil {
		return uploadError(ctx, err)
	}

	return nil
}

// Stage copies the file a request brought, which goes away with the request, to where a queued job finds it.
func Stage(ctx context.Context, path string) (string, error) {
	staged := services.From(ctx).Koel.TemporaryPath(str.ULID())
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

// upload is a file on its way to become a song.
type upload struct {
	storageType enums.SongStorageType
	storage     songstorage.Storage
	uploader    models.User
	name        string

	// path is where the file is on this server.
	path string

	// location is where the storage has the file. It's empty until the file is stored.
	location string
}

// Handle stores the file under the name the uploader gave it and scans it into a song. A failure takes back both.
func Handle(ctx context.Context, path, name string, uploader models.User) (models.Song, error) {
	storageType := services.From(ctx).Koel.StorageDriver.UploadStorage()

	return process(ctx, &upload{
		storageType: storageType,
		storage:     songstorage.For(ctx, storageType),
		uploader:    uploader,
		name:        name,
		path:        path,
	})
}

func process(ctx context.Context, upload *upload) (models.Song, error) {
	defer upload.releasePath(ctx)

	song, err := upload.becomeSong(ctx)
	if err != nil {
		if _, isWaiting := errors.AsType[*DuplicateError](err); !isWaiting && upload.location != "" {
			upload.takeBack(ctx)
		}

		return models.Song{}, err
	}

	upload.announce(ctx, song)

	return song, nil
}

func (upload *upload) becomeSong(ctx context.Context) (models.Song, error) {
	if !preferencesOf(ctx, upload.uploader).DetectDuplicateUploads {
		return upload.storeAndScan(ctx)
	}

	hashes, err := hashesOf(upload.path)
	if err != nil {
		return models.Song{}, err
	}

	var song models.Song
	lock := cache.Lock(support.CacheKey("upload", upload.uploader.AuthIdentifier(), hashes[0]), processingTime)
	err = lock.BlockRun(ctx, sameFileWaitTime, func(ctx context.Context) error {
		existing, err := upload.findSongWithSameFile(ctx, hashes)
		if err != nil {
			return err
		}

		if existing != nil {
			return upload.waitBeside(ctx, *existing)
		}

		song, err = upload.storeAndScan(ctx)

		return err
	})

	return song, err
}

// findSongWithSameFile hashes the songs of the same size that have no hash yet, since scans don't.
func (upload *upload) findSongWithSameFile(ctx context.Context, hashes []string) (*models.Song, error) {
	existing, err := repositories.FindSongOfOwnerByHash(ctx, upload.uploader, hashes)
	if existing != nil || err != nil {
		return existing, err
	}

	file, err := os.Stat(upload.path)
	if err != nil {
		return nil, err
	}

	songs, err := repositories.GetLocalSongsOfOwnerWithoutHash(ctx, upload.uploader, file.Size())
	if err != nil {
		return nil, err
	}

	for i := range songs {
		if err := library.StoreMissingHash(ctx, &songs[i]); err != nil {
			laravel.Report(ctx, err)

			continue
		}

		if slices.Contains(hashes, *songs[i].Hash) {
			return &songs[i], nil
		}
	}

	return nil, nil
}

func (upload *upload) storeAndScan(ctx context.Context) (models.Song, error) {
	if err := upload.store(ctx); err != nil {
		return models.Song{}, uploadError(ctx, err)
	}

	song, err := upload.scan(ctx)
	if err != nil {
		return models.Song{}, failureOf(ctx, err)
	}

	return song, nil
}

func (upload *upload) store(ctx context.Context) error {
	if upload.location != "" {
		return nil
	}

	location, err := upload.storage.StoreUpload(ctx, upload.path, upload.name, upload.uploader)
	if err != nil {
		return err
	}
	upload.location = location

	if upload.storageType == enums.LocalStorage {
		upload.path = location
	}

	return nil
}

// waitBeside keeps the file until the uploader decides whether they want it next to the song they have.
func (upload *upload) waitBeside(ctx context.Context, existing models.Song) error {
	if err := upload.store(ctx); err != nil {
		return uploadError(ctx, err)
	}

	duplicate := models.DuplicateUpload{
		UserID:         upload.uploader.ID,
		ExistingSongID: &existing.ID,
		Location:       upload.location,
		Storage:        upload.storageType,
		FileName:       &upload.name,
	}
	if err := model.Create(ctx, &duplicate); err != nil {
		return failureOf(ctx, err)
	}
	duplicate.ExistingSong = &existing

	return &DuplicateError{Upload: duplicate}
}

func uploadError(ctx context.Context, err error) error {
	if errors.Is(err, songstorage.ErrMediaPathNotSet) {
		return err
	}

	if errors.Is(err, songstorage.ErrDriveMissing) {
		report(ctx, err)

		return err
	}

	return failureOf(ctx, err)
}

// scan leaves neither a song nor empty albums and artists when it fails.
func (upload *upload) scan(ctx context.Context) (models.Song, error) {
	information, err := library.ReadUploadedFile(upload.path, upload.name)
	if err != nil {
		return models.Song{}, err
	}
	information.Path = upload.location
	information.Storage = upload.storageType

	song, err := library.CreateOrUpdateSongFromScan(ctx, information, library.ScanConfiguration{
		Owner:                   upload.uploader,
		MakesPublic:             preferencesOf(ctx, upload.uploader).MakeUploadsPublic,
		ExtractsFolderStructure: upload.storageType == enums.LocalStorage,
	})
	if err != nil {
		upload.forgetSong(ctx)
	}

	return song, err
}

// releasePath lets scans see the file that StoreUpload kept from them.
func (upload *upload) releasePath(ctx context.Context) {
	if upload.location == "" || upload.storageType != enums.LocalStorage {
		return
	}

	if err := library.ReleaseUploadPath(ctx, upload.location); err != nil {
		laravel.Report(ctx, err)
	}
}

// forgetSong and takeBack go on when the uploader is gone.
func (upload *upload) forgetSong(ctx context.Context) {
	if err := library.ForgetSongAt(context.WithoutCancel(ctx), upload.location, upload.uploader); err != nil {
		laravel.Report(ctx, err)
	}
}

func (upload *upload) takeBack(ctx context.Context) {
	path := upload.storageType.PathOf(upload.location)
	if err := upload.storage.Delete(context.WithoutCancel(ctx), path, false); err != nil {
		laravel.Report(ctx, err)
	}
}

// announce only reports its failures, since the song is there already.
func (upload *upload) announce(ctx context.Context, song models.Song) {
	ctx = context.WithoutCancel(ctx)

	scanned := events.SongScanned{Song: song}
	if upload.storageType != enums.LocalStorage {
		scanned.TemporaryCopy = upload.path
	}

	if err := event.Dispatch(ctx, scanned); err != nil {
		laravel.Report(ctx, err)
	}

	changed := events.LibraryChanged{OrganizationIDs: []string{upload.uploader.OrganizationID}}
	if err := event.Dispatch(ctx, changed); err != nil {
		laravel.Report(ctx, err)
	}
}

func preferencesOf(ctx context.Context, user models.User) values.UserPreferences {
	return user.Preferences(services.From(ctx).Streaming.BitRate())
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
