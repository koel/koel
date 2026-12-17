// Package lookups holds what every third-party client shares: a cache of what a source found or didn't, GetJSON to read
// its answers, IsBusy to tell when it's too busy, and how long to wait for it.
package lookups

import (
	"context"
	"errors"
	"net/http"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/rate"
)

const (
	Week  = 7 * 24 * time.Hour
	Month = 30 * 24 * time.Hour

	// Timeout is how long one request to a source may take, because a visitor may be waiting for it.
	Timeout = 10 * time.Second
)

type answer[T any] struct {
	Found *T `json:"found"`
}

// Remember finds something once, and keeps finding nothing for a week. A failure is reported and finds nothing, but
// isn't remembered. Only a source that is too busy gives an error, a *rate.TooManyAttemptsError.
func Remember[T any](
	ctx context.Context, key string, lifetime time.Duration, find func(ctx context.Context) (*T, error),
) (*T, error) {
	cached, isCached, err := store(ctx).Get[answer[T]](ctx, key)
	if err != nil {
		laravel.Report(ctx, err)
	}

	if isCached {
		return cached.Found, nil
	}

	found, err := find(ctx)
	if IsBusy(err) {
		return nil, err
	}

	if err != nil {
		laravel.Report(ctx, err)

		return nil, nil
	}

	if found == nil {
		lifetime = Week
	}

	Keep(ctx, key, found, lifetime)

	return found, nil
}

// Keep stores a finding for Remember, or that there is none.
func Keep[T any](ctx context.Context, key string, found *T, lifetime time.Duration) {
	if err := store(ctx).Put(ctx, key, answer[T]{found}, lifetime); err != nil {
		laravel.Report(ctx, err)
	}
}

// store is a table of its own, so clearing Koel's cache doesn't throw years of lookups away.
func store(ctx context.Context) *cache.Cache {
	connection := db.From(ctx)

	return cache.New(cache.NewDatabaseStore(connection, "encyclopedia_cache", connection, "cache_locks"), "")
}

func IsBusy(err error) bool {
	_, isBusy := errors.AsType[*rate.TooManyAttemptsError](err)

	return isBusy
}

// GetJSON reads a source's answer. A source that doesn't know the thing asked for, or refuses its identifier, gives
// the zero value.
func GetJSON[T any](ctx context.Context, client *httpclient.Client, url string) (T, error) {
	var found T

	response, err := client.AcceptJSON().Timeout(Timeout).Get(ctx, url)
	if err != nil {
		return found, err
	}

	if response.Status == http.StatusNotFound || response.Status == http.StatusBadRequest {
		return found, nil
	}

	if err := response.EnsureSuccessful(); err != nil {
		return found, err
	}

	return response.JSON[T]()
}
