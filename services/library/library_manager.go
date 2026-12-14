package library

import (
	"context"
	"errors"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/repositories"
	"app/services/searchindex"
)

const (
	idsPerQuery = 500

	// firstSongTime is how long a new album or artist may wait for its first song before a prune takes it for empty.
	firstSongTime = time.Minute
)

// PruneResult is what a prune removed, or would remove on a dry run.
type PruneResult struct {
	Albums  []models.Album
	Artists []models.Artist
	Genres  []models.Genre
}

// Prune removes the albums, artists and genres no song uses anymore. New albums and artists stay a little longer.
func Prune(ctx context.Context, dryRun bool) (PruneResult, error) {
	var result PruneResult
	oldEnough := date.Now(ctx).Add(-firstSongTime)

	albums, err := repositories.GetEmptyAlbumsCreatedBefore(ctx, oldEnough)
	if err != nil {
		return result, err
	}

	if !dryRun {
		if albums, err = deleteEmptyAlbums(ctx, albums); err != nil {
			return result, err
		}
	}
	result.Albums = albums

	artists, err := repositories.GetEmptyArtistsCreatedBefore(ctx, oldEnough)
	if err != nil {
		return result, err
	}

	if !dryRun {
		if artists, err = deleteEmptyArtists(ctx, artists); err != nil {
			return result, err
		}
	}
	result.Artists = artists

	if dryRun {
		result.Genres, err = repositories.GetEmptyGenres(ctx)
	} else {
		result.Genres, err = pruneGenres(ctx)
	}

	return result, err
}

func deleteEmptyAlbums(ctx context.Context, candidates []models.Album) ([]models.Album, error) {
	deleted, err := deleteUnusedRows(ctx, idsOfAlbums(candidates), repositories.LockEmptyAlbums)

	return deleted, errors.Join(err, searchindex.SyncAfterCommit(ctx, deleted))
}

func deleteEmptyArtists(ctx context.Context, candidates []models.Artist) ([]models.Artist, error) {
	deleted, err := deleteUnusedRows(ctx, idsOfArtists(candidates), repositories.LockEmptyArtists)

	return deleted, errors.Join(err, searchindex.SyncAfterCommit(ctx, deleted))
}

func pruneGenres(ctx context.Context) ([]models.Genre, error) {
	candidates, err := repositories.GetEmptyGenres(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, len(candidates))
	for i, genre := range candidates {
		ids[i] = genre.ID
	}

	return deleteUnusedRows(ctx, ids, repositories.LockEmptyGenres)
}

func idsOfAlbums(albums []models.Album) []string {
	ids := make([]string, len(albums))
	for i, album := range albums {
		ids[i] = album.ID
	}

	return ids
}

func idsOfArtists(artists []models.Artist) []string {
	ids := make([]string, len(artists))
	for i, artist := range artists {
		ids[i] = artist.ID
	}

	return ids
}

// deleteUnusedRows deletes the rows that are still unused once locked, since deleting one that got a song meanwhile
// would take the song along.
func deleteUnusedRows[M, ID any](
	ctx context.Context,
	ids []ID,
	lockUnused func(ctx context.Context, ids []ID) ([]M, error),
) ([]M, error) {
	var deleted []M
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		var unused []M
		err := retryConflicts(ctx, func() error {
			return db.Transaction(ctx, func(ctx context.Context) error {
				var err error
				if unused, err = lockUnused(ctx, chunk); err != nil {
					return err
				}

				_, err = model.Query[M]().WhereIn("id", model.Keys(unused)).Delete(ctx)

				return err
			})
		})
		if err != nil {
			return deleted, err
		}

		deleted = append(deleted, unused...)
	}

	return deleted, nil
}

// DeleteLocalSongsMissingFromScan removes the local songs whose files the scan didn't find, and says how many.
func DeleteLocalSongsMissingFromScan(ctx context.Context, scanID string, listedAt time.Time) (int64, error) {
	missingIDs, err := repositories.GetIDsOfLocalSongsMissingFromScan(ctx, scanID, listedAt)
	if err != nil {
		return 0, err
	}

	return deleteSongs(ctx, missingIDs)
}

func deleteSongs(ctx context.Context, ids []string) (int64, error) {
	var deleted int64
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		count, err := model.Query[models.Song]().WhereIn("id", chunk).Delete(ctx)
		if err != nil {
			return deleted, err
		}

		deleted += count
	}

	songs := make([]models.Song, len(ids))
	for i, id := range ids {
		songs[i].ID = id
	}

	return deleted, searchindex.SyncAfterCommit(ctx, songs)
}
