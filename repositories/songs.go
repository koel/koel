package repositories

import (
	"context"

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
