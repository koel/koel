package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// FindTranscode finds the song's transcode at the bit rate, a preview or a full one.
func FindTranscode(ctx context.Context, songID string, bitRate int, isPreview bool) (*models.Transcode, error) {
	return optional(model.Query[models.Transcode]().
		WhereEq("song_id", songID).
		WhereEq("bit_rate", bitRate).
		WhereEq("is_preview", isPreview).
		First(ctx))
}
