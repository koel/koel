package repositories

import (
	"context"
	"iter"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

func PaginateSongs(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.Song], error) {
	return model.Query[models.Song]().
		With("album").
		OrderBy("title").
		OrderBy("id").
		Paginate(ctx, page)
}

func FindSong(ctx context.Context, id string) (models.Song, error) {
	return model.Query[models.Song]().Find(ctx, id)
}

func CountSongsWithoutPreview(ctx context.Context) (int, error) {
	return songsWithoutPreview().Count(ctx)
}

func LazyGetSongsWithoutPreview(ctx context.Context) iter.Seq2[models.Song, error] {
	return songsWithoutPreview().LazyByID(ctx, 500)
}

func songsWithoutPreview() *model.Builder[models.Song] {
	previews := db.Table("transcodes").
		WhereColumn("transcodes.song_id", "=", "songs.id").
		WhereEq("transcodes.is_preview", true)

	return model.Query[models.Song]().WhereNull("podcast_id").WhereNotExists(previews)
}
