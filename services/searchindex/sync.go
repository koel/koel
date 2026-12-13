package searchindex

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/search"

	"app/models"
)

// SyncAfterCommit syncs the rows a query wrote, which fires no model events. Rows can be slices of models holding
// only their IDs, or queries. Like after a model event, a failure is reported and the write stands.
func SyncAfterCommit(ctx context.Context, rows ...any) error {
	return db.AfterCommit(ctx, func(ctx context.Context) error {
		for _, some := range rows {
			if err := search.Sync(ctx, some); err != nil {
				laravel.Report(ctx, err)
			}
		}

		return nil
	})
}

// SyncSongsAfterCommit syncs the songs, and the albums and artists they belong to.
func SyncSongsAfterCommit(ctx context.Context, songs []models.Song) error {
	var albumIDs, artistIDs []string
	for _, song := range songs {
		if song.AlbumID != nil {
			albumIDs = append(albumIDs, *song.AlbumID)
		}

		if song.ArtistID != nil {
			artistIDs = append(artistIDs, *song.ArtistID)
		}
	}

	return SyncAfterCommit(ctx,
		songs,
		model.Query[models.Album]().WhereIn("id", albumIDs),
		model.Query[models.Artist]().WhereIn("id", artistIDs),
		model.Query[models.Artist]().WhereHas("albums", func(albums *model.Builder[models.Album]) *model.Builder[models.Album] {
			return albums.WhereIn("id", albumIDs)
		}),
	)
}
