package library

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/repositories"
	"app/services/searchindex"
)

const idsPerQuery = 500

// PruneResult is what a prune removed, or would remove on a dry run.
type PruneResult struct {
	Albums  []models.Album
	Artists []models.Artist
	Genres  []models.Genre
}

// Prune removes the albums, artists and genres no song uses anymore.
func Prune(ctx context.Context, dryRun bool) (PruneResult, error) {
	var result PruneResult

	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if result.Albums, err = repositories.GetEmptyAlbums(ctx); err != nil {
			return err
		}

		if !dryRun {
			if err := deleteByIDs[models.Album](ctx, model.Keys(result.Albums)); err != nil {
				return err
			}
		}

		if result.Artists, err = repositories.GetEmptyArtists(ctx); err != nil {
			return err
		}

		if result.Genres, err = repositories.GetEmptyGenres(ctx); err != nil {
			return err
		}

		if dryRun {
			return nil
		}

		if err := deleteByIDs[models.Artist](ctx, model.Keys(result.Artists)); err != nil {
			return err
		}

		if err := deleteByIDs[models.Genre](ctx, model.Keys(result.Genres)); err != nil {
			return err
		}

		return searchindex.SyncAfterCommit(ctx, result.Albums, result.Artists)
	})

	return result, err
}

func deleteByIDs[M any](ctx context.Context, ids []any) error {
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		if _, err := model.Query[M]().WhereIn("id", chunk).Delete(ctx); err != nil {
			return err
		}
	}

	return nil
}

// DeleteLocalSongsMissingFromScan removes the local songs whose files the scan didn't find, and says how many.
func DeleteLocalSongsMissingFromScan(ctx context.Context, scanID string) (int64, error) {
	missingIDs, err := repositories.GetIDsOfLocalSongsMissingFromScan(ctx, scanID)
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
