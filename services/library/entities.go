package library

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
	"app/repositories"
	"app/services"
)

const creationLockTime = 10 * time.Second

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

func GetOrCreateGenre(ctx context.Context, name string) (models.Genre, error) {
	name = strings.TrimSpace(name)

	find := func(ctx context.Context) (*models.Genre, error) {
		return repositories.FindGenreByName(ctx, name)
	}
	create := func(ctx context.Context) (models.Genre, error) {
		genre := models.Genre{PublicID: strings.ToLower(str.ULID()), Name: name}

		return genre, model.Create(ctx, &genre)
	}

	return getOrCreate(ctx, "genre:create:"+strings.ToLower(name), find, create)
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

func valueOf[T any](pointer *T) T {
	var zero T
	if pointer == nil {
		return zero
	}

	return *pointer
}

func setArtistMBIDIfMissing(ctx context.Context, artist *models.Artist, mbid *string) error {
	stored, err := setMBIDIfMissing[models.Artist](ctx, artist.ID, artist.MBID, mbid)
	if stored {
		artist.MBID = mbid
	}

	return err
}

func setAlbumMBIDIfMissing(ctx context.Context, album *models.Album, mbid *string) error {
	stored, err := setMBIDIfMissing[models.Album](ctx, album.ID, album.MBID, mbid)
	if stored {
		album.MBID = mbid
	}

	return err
}

// setMBIDIfMissing never replaces an MBID, not even one another scan stored a moment ago.
func setMBIDIfMissing[M any](ctx context.Context, id string, current, mbid *string) (bool, error) {
	if mbid == nil || *mbid == "" || current != nil {
		return false, nil
	}

	stored, err := model.Query[M]().WhereEq("id", id).WhereNull("mbid").Update(ctx, map[string]any{"mbid": *mbid})

	return stored > 0, err
}

func syncGenres(ctx context.Context, song *models.Song, genres string) error {
	var ids []int64
	for _, name := range models.GenreNames(genres) {
		genre, err := GetOrCreateGenre(ctx, name)
		if err != nil {
			return err
		}

		ids = append(ids, genre.ID)
	}

	_, err := model.Sync(ctx, song, "genres", ids)

	return err
}
