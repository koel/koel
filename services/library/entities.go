package library

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
	"app/repositories"
	"app/services"
)

const (
	creationLockTime = 10 * time.Second
	writeAttempts    = 10

	// mariaDBRecordChanged is its error for a row that changed since the transaction first read, which it tells clients to
	// handle like a deadlock.
	mariaDBRecordChanged = "1020"
)

// GetOrCreateArtist finds the artist by name, among the user's artists on Koel Plus, or creates it.
func GetOrCreateArtist(ctx context.Context, userID int64, name string) (models.Artist, error) {
	name = models.NormalizeArtistName(name)

	plus, err := services.IsPlus(ctx)
	if err != nil {
		return models.Artist{}, err
	}

	var owner *int64
	if plus {
		owner = &userID
	}

	find := func(ctx context.Context) (*models.Artist, error) {
		return repositories.FindArtistByName(ctx, name, owner)
	}
	create := func(ctx context.Context) (models.Artist, error) {
		artist := models.Artist{StoredName: name, UserID: userID}

		return artist, model.Create(ctx, &artist)
	}

	return getOrCreate(ctx, fmt.Sprintf("artist:create:%d:%s", userID, strings.ToLower(name)), find, create)
}

func GetOrCreateAlbum(ctx context.Context, artist models.Artist, name string) (models.Album, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = models.UnknownAlbumName
	}

	find := func(ctx context.Context) (*models.Album, error) {
		return repositories.FindAlbumOfArtistByName(ctx, artist, name)
	}
	create := func(ctx context.Context) (models.Album, error) {
		artistName := artist.Name()
		album := models.Album{StoredName: name, ArtistID: artist.ID, ArtistName: &artistName, UserID: artist.UserID}

		return album, model.Create(ctx, &album)
	}

	return getOrCreate(ctx, fmt.Sprintf("album:create:%s:%s", artist.ID, strings.ToLower(name)), find, create)
}

// getOrCreate looks again under the lock, so parallel scans of one album make it once.
func getOrCreate[T any](
	ctx context.Context,
	lockName string,
	find func(context.Context) (*T, error),
	create func(context.Context) (T, error),
) (T, error) {
	var found T

	existing, err := find(ctx)
	if existing != nil || err != nil {
		return valueOf(existing), err
	}

	err = cache.Lock(lockName, creationLockTime).BlockRun(ctx, creationLockTime, func(ctx context.Context) error {
		existing, err := find(ctx)
		if err != nil {
			return err
		}

		if existing != nil {
			found = *existing

			return nil
		}

		found, err = create(ctx)

		return err
	})

	return found, err
}

// whileHolding is lock.BlockRun for the many locks of a scan, where MySQL finds deadlocks in the lock table. It takes the
// lock again after one.
func whileHolding(ctx context.Context, lock *cache.AtomicLock, wait time.Duration, work func(context.Context) error) error {
	if err := retryConflicts(ctx, func() error { return lock.Block(ctx, wait) }); err != nil {
		return err
	}
	defer lock.Release(ctx)

	return work(ctx)
}

func valueOf[T any](pointer *T) T {
	var zero T
	if pointer == nil {
		return zero
	}

	return *pointer
}

func setArtistMBIDIfMissing(ctx context.Context, artist *models.Artist, mbid *string) error {
	stored, err := SetMBIDIfMissing[models.Artist](ctx, artist.ID, artist.MBID, mbid)
	if stored {
		artist.MBID = mbid
	}

	return err
}

func setAlbumMBIDIfMissing(ctx context.Context, album *models.Album, mbid *string) error {
	stored, err := SetMBIDIfMissing[models.Album](ctx, album.ID, album.MBID, mbid)
	if stored {
		album.MBID = mbid
	}

	return err
}

// SetMBIDIfMissing never replaces an MBID, not even one another scan stored a moment ago.
func SetMBIDIfMissing[M any](ctx context.Context, id string, current, mbid *string) (bool, error) {
	if mbid == nil || *mbid == "" || current != nil {
		return false, nil
	}

	stored, err := model.Query[M]().WhereEq("id", id).WhereNull("mbid").Update(ctx, map[string]any{"mbid": *mbid})

	return stored > 0, err
}

// retryConflicts writes again when another request got in the way, such as a Prune that removed an artist, an album or a
// genre before its first song was on it.
func retryConflicts(ctx context.Context, write func() error) error {
	for range writeAttempts - 1 {
		if err := write(); !isConflict(ctx, err) {
			return err
		}
	}

	return write()
}

func isConflict(ctx context.Context, err error) bool {
	failure := db.FailureOf(err)
	if failure == db.ForeignKeyViolation || db.IsNotFound(err) {
		return true
	}

	// These end the whole transaction, so only its outermost caller can start again.
	if db.InTransaction(ctx) {
		return false
	}

	query, ok := errors.AsType[*db.QueryError](err)

	return failure == db.Deadlock || ok && query.Code == mariaDBRecordChanged
}

// writeGenres creates the missing genres and puts them on the song in one go, so no Prune sees them without a song.
func writeGenres(ctx context.Context, song *models.Song, genres string) error {
	return retryConflicts(ctx, func() error {
		return transactionCreatingGenres(ctx, genres, func(ctx context.Context) error {
			return syncGenres(ctx, song, genres)
		})
	})
}

// transactionCreatingGenres keeps the missing genres locked until the transaction has ended, since others can't find
// them before that and would create them again.
func transactionCreatingGenres(ctx context.Context, genres string, write func(context.Context) error) error {
	names := models.GenreNames(strings.ToLower(genres))

	return whileLockingMissingGenres(ctx, names, func(ctx context.Context) error {
		return db.Transaction(ctx, write)
	})
}

func whileLockingMissingGenres(ctx context.Context, names []string, write func(context.Context) error) error {
	if len(names) == 0 {
		return write(ctx)
	}

	writeLockingOthers := func(ctx context.Context) error {
		return whileLockingMissingGenres(ctx, names[1:], write)
	}

	genre, err := repositories.FindGenreByName(ctx, names[0])
	if err != nil {
		return err
	}

	if genre != nil {
		return writeLockingOthers(ctx)
	}

	return cache.Lock("genre:create:"+names[0], creationLockTime).BlockRun(ctx, creationLockTime, writeLockingOthers)
}

// syncGenres needs the transaction of transactionCreatingGenres.
func syncGenres(ctx context.Context, song *models.Song, genres string) error {
	var ids []int64
	for _, name := range models.GenreNames(genres) {
		genre, err := repositories.FindGenreByName(ctx, name)
		if err != nil {
			return err
		}

		if genre == nil {
			genre = &models.Genre{PublicID: strings.ToLower(str.ULID()), Name: name}
			if err := model.Create(ctx, genre); err != nil {
				return err
			}
		}

		ids = append(ids, genre.ID)
	}

	_, err := model.Sync(ctx, song, "genres", ids)

	return err
}
