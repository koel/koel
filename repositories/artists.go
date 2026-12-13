package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func FindArtist(ctx context.Context, id string) (models.Artist, error) {
	return model.Find[models.Artist](ctx, id)
}
