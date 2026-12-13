// Package ratings keeps the stars users give songs, albums, artists and podcasts.
package ratings

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// Rate gives the item of the type the user's stars, or clears them with a rating of 0.
func Rate[T any](ctx context.Context, user models.User, id string, stars int64) error {
	itemType := model.MorphName[T]()
	if stars == 0 {
		_, err := model.Query[models.Rating]().
			WhereEq("user_id", user.ID).
			WhereEq("rateable_type", itemType).
			WhereEq("rateable_id", id).
			Delete(ctx)

		return err
	}

	rating := models.Rating{UserID: user.ID, RateableType: itemType, RateableID: id, Rating: stars}
	_, err := model.Upsert(ctx, []models.Rating{rating}, []string{"user_id", "rateable_id", "rateable_type"}, "rating", "updated_at")

	return err
}
