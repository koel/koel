package repositories

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// FindLatestBroadcastEventIDBefore is 0 when no event is that old.
func FindLatestBroadcastEventIDBefore(ctx context.Context, storedBefore time.Time) (int64, error) {
	event, err := optional(model.Query[models.BroadcastEvent]().
		WhereLt("created_at", storedBefore).
		OrderByDesc("id").
		First(ctx))
	if event == nil || err != nil {
		return 0, err
	}

	return event.ID, nil
}

func GetBroadcastEventsSince(ctx context.Context, storedSince time.Time) ([]models.BroadcastEvent, error) {
	return model.Query[models.BroadcastEvent]().WhereGe("created_at", storedSince).OrderBy("id").Get(ctx)
}

// GetBroadcastEventsAfter is the oldest events with a higher ID, along with the ones that have the missing IDs.
func GetBroadcastEventsAfter(ctx context.Context, highestID int64, missingIDs []int64, limit int) ([]models.BroadcastEvent, error) {
	return model.Query[models.BroadcastEvent]().
		WhereGt("id", highestID).
		OrWhereGroup(func(events *model.Builder[models.BroadcastEvent]) *model.Builder[models.BroadcastEvent] {
			return events.WhereIn("id", missingIDs)
		}).
		OrderBy("id").
		Limit(limit).
		Get(ctx)
}
