package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// FindAlbumWithSongs finds the album with its songs in disc and track order.
func FindAlbumWithSongs(ctx context.Context, id string) (models.Album, error) {
	return model.Query[models.Album]().
		WithQuery("songs", func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
			return songs.OrderBy("disc").OrderBy("track").OrderBy("title")
		}).
		Find(ctx, id)
}

func GetAlbumsOfArtist(ctx context.Context, artist models.Artist) ([]models.Album, error) {
	return model.Related[models.Album](&artist, "albums").OrderBy("name").Get(ctx)
}
