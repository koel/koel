package library

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"

	"app/repositories"
	"app/support"
	"app/values"
)

const summaryLifetime = 24 * time.Hour

var changedAtKey = support.CacheKey("library changed at")

type cachedSummary[T any] struct {
	ChangedAt int64 `json:"library_changed_at"`
	Value     T     `json:"value"`
}

// MarkChanged makes the summaries cached before now stale.
func MarkChanged(ctx context.Context) error {
	return cache.Put(ctx, changedAtKey, date.Now(ctx).UnixMicro(), support.Forever)
}

func GenreSummaries(ctx context.Context, viewer repositories.Viewer) ([]values.GenreSummary, error) {
	return rememberSummary(ctx, viewer, "genre summaries", repositories.GetGenreSummaries)
}

func SongCount(ctx context.Context, viewer repositories.Viewer) (int, error) {
	return rememberSummary(ctx, viewer, "song count", repositories.CountSongsOfViewer)
}

func SongLength(ctx context.Context, viewer repositories.Viewer) (float64, error) {
	return rememberSummary(ctx, viewer, "song length", repositories.GetTotalSongLength)
}

// rememberSummary keeps what the viewer sees of the library for a day, or until the library changes.
func rememberSummary[T any](
	ctx context.Context,
	viewer repositories.Viewer,
	name string,
	compute func(context.Context, repositories.Viewer) (T, error),
) (T, error) {
	changedAt, _, err := cache.Get[int64](ctx, changedAtKey)
	if err != nil {
		return *new(T), err
	}

	media := "own media only"
	if viewer.IncludesPublicMedia {
		media = "with public media"
	}
	key := support.CacheKey("library summary", strconv.FormatInt(viewer.ID, 10), media, name)

	cached, found, err := cache.Get[cachedSummary[T]](ctx, key)
	if err != nil {
		return *new(T), err
	}

	if found && cached.ChangedAt == changedAt {
		return cached.Value, nil
	}

	value, err := compute(ctx, viewer)
	if err != nil {
		return value, err
	}

	return value, cache.Put(ctx, key, cachedSummary[T]{ChangedAt: changedAt, Value: value}, summaryLifetime)
}
