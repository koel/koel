// Package favorites marks songs, albums, artists, podcasts and radio stations as a user's favorites.
package favorites

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/enums"
	"app/events"
	"app/models"
	"app/repositories"
)

const rowsPerQuery = 500

// Toggle gives the new favorite, or nil when the item was one already and no longer is.
func Toggle(ctx context.Context, user models.User, itemType enums.FavoriteableType, id string) (*models.Favorite, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.Favorite, error) {
		if err := repositories.LockUser(ctx, user.ID); err != nil {
			return nil, err
		}

		removed, err := favoritesOf(user).
			WhereEq("favoriteable_type", itemType).
			WhereEq("favoriteable_id", id).
			Delete(ctx)
		if err != nil {
			return nil, err
		}

		var favorite *models.Favorite
		if removed == 0 {
			added, err := addAtEnd(ctx, user, itemType, []string{id})
			if err != nil {
				return nil, err
			}
			favorite = &added[0]
		}

		return favorite, dispatchChange(ctx, user, itemType, []string{id}, favorite != nil)
	})
}

// Change is Add or Remove.
type Change func(ctx context.Context, user models.User, itemType enums.FavoriteableType, ids []string) error

// ChangeTogether changes items of several types, or none of them when one change fails.
func ChangeTogether(ctx context.Context, user models.User, change Change, idsByType map[enums.FavoriteableType][]string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for itemType, ids := range idsByType {
			if len(ids) == 0 {
				continue
			}

			if err := change(ctx, user, itemType, ids); err != nil {
				return err
			}
		}

		return nil
	})
}

// Add puts the items after the user's other favorites, in order. One that's a favorite already moves there too.
func Add(ctx context.Context, user models.User, itemType enums.FavoriteableType, ids []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := repositories.LockUser(ctx, user.ID); err != nil {
			return err
		}

		if _, err := addAtEnd(ctx, user, itemType, ids); err != nil {
			return err
		}

		return dispatchChange(ctx, user, itemType, ids, true)
	})
}

func addAtEnd(ctx context.Context, user models.User, itemType enums.FavoriteableType, ids []string) ([]models.Favorite, error) {
	last, err := favoritesOf(user).Max[*int64](ctx, "position")
	if err != nil {
		return nil, err
	}

	var position int64
	if last != nil {
		position = *last + 1
	}

	added := make([]models.Favorite, len(ids))
	for i, id := range ids {
		added[i] = models.Favorite{
			UserID:           user.ID,
			FavoriteableType: string(itemType),
			FavoriteableID:   id,
			Position:         position + int64(i),
			CreatedAt:        date.Now(ctx),
		}
	}

	return added, save(ctx, added, "created_at", "position")
}

func Remove(ctx context.Context, user models.User, itemType enums.FavoriteableType, ids []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for chunk := range slices.Chunk(ids, rowsPerQuery) {
			_, err := favoritesOf(user).
				WhereEq("favoriteable_type", itemType).
				WhereIn("favoriteable_id", chunk).
				Delete(ctx)
			if err != nil {
				return err
			}
		}

		return dispatchChange(ctx, user, itemType, ids, false)
	})
}

// MoveSongs puts the favorite songs next to the target, in the order given, and shifts the favorites after them.
func MoveSongs(ctx context.Context, user models.User, ids []string, targetID string, placement enums.Placement) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := repositories.LockUser(ctx, user.ID); err != nil {
			return err
		}

		rows, err := getSongFavorites(ctx, user, append(slices.Clone(ids), targetID))
		if err != nil {
			return err
		}

		target, exists := rows[targetID]
		if !exists {
			return nil
		}

		position := target.Position
		if placement == enums.PlaceAfter {
			position++
		}

		return placeAt(ctx, user, position, inOrder(rows, ids))
	})
}

func getSongFavorites(ctx context.Context, user models.User, ids []string) (map[string]models.Favorite, error) {
	rows := make(map[string]models.Favorite, len(ids))
	for chunk := range slices.Chunk(ids, rowsPerQuery) {
		found, err := favoritesOf(user).
			WhereEq("favoriteable_type", enums.FavoritePlayable).
			WhereIn("favoriteable_id", chunk).
			Get(ctx)
		if err != nil {
			return nil, err
		}

		for _, favorite := range found {
			rows[favorite.FavoriteableID] = favorite
		}
	}

	return rows, nil
}

func inOrder(rows map[string]models.Favorite, ids []string) []models.Favorite {
	var ordered []models.Favorite
	for _, id := range ids {
		if favorite, exists := rows[id]; exists {
			ordered = append(ordered, favorite)
			delete(rows, id)
		}
	}

	return ordered
}

func placeAt(ctx context.Context, user models.User, position int64, moving []models.Favorite) error {
	if len(moving) == 0 {
		return nil
	}

	_, err := favoritesOf(user).
		Where("position", ">=", position).
		Increment(ctx, "position", int64(len(moving)))
	if err != nil {
		return err
	}

	for i := range moving {
		moving[i].Position = position + int64(i)
	}

	return save(ctx, moving, "position")
}

func save(ctx context.Context, rows []models.Favorite, columns ...string) error {
	for chunk := range slices.Chunk(rows, rowsPerQuery) {
		_, err := model.Upsert(ctx, chunk, []string{"user_id", "favoriteable_id", "favoriteable_type"}, columns...)
		if err != nil {
			return err
		}
	}

	return nil
}

func favoritesOf(user models.User) *model.Builder[models.Favorite] {
	return model.Query[models.Favorite]().WhereEq("user_id", user.ID)
}

func dispatchChange(ctx context.Context, user models.User, itemType enums.FavoriteableType, ids []string, areFavorites bool) error {
	if itemType != enums.FavoritePlayable || len(ids) == 0 {
		return nil
	}

	return event.Dispatch(ctx, events.SongFavoritesChanged{User: user, SongIDs: ids, AreFavorites: areFavorites})
}
