package musicbrainz

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/rate"

	"app/services"
)

const (
	requestKey = "musicbrainz requests"
	backOffKey = "musicbrainz back-off"

	// inlineWait is how long a lookup may wait for its turns when no queue can take it over.
	inlineWait = 3 * time.Second
)

// backOff is how long nobody asks MusicBrainz again after it said to slow down.
var backOff = rate.Per(1, 30*time.Second)

type deadlineKey struct{}

// WaitForTurns lets the lookups made with the context wait this long for their turns.
func WaitForTurns(ctx context.Context, longest time.Duration) context.Context {
	return context.WithValue(ctx, deadlineKey{}, time.Now().Add(longest))
}

// CanQueueLookups reports whether a lookup that MusicBrainz is too busy for can wait on the queue.
func CanQueueLookups(ctx context.Context) bool {
	return config.From(ctx).Queue.Default != "sync"
}

// waitForTurn gives a *rate.TooManyAttemptsError when the wait would outlast the deadline.
func waitForTurn(ctx context.Context) error {
	deadline := deadlineOf(ctx)

	for {
		err := takeTurn(ctx)

		tooMany, isBusy := errors.AsType[*rate.TooManyAttemptsError](err)
		if !isBusy || time.Now().Add(tooMany.RetryAfter).After(deadline) {
			return err
		}

		if err := sleep(ctx, tooMany.RetryAfter); err != nil {
			return err
		}
	}
}

func deadlineOf(ctx context.Context) time.Time {
	if deadline, ok := ctx.Value(deadlineKey{}).(time.Time); ok {
		return deadline
	}

	if CanQueueLookups(ctx) {
		return time.Now()
	}

	return time.Now().Add(inlineWait)
}

func takeTurn(ctx context.Context) error {
	if _, err := rate.Check(ctx, backOffKey, backOff); err != nil {
		return err
	}

	_, err := rate.Attempt(ctx, requestKey, services.From(ctx).MusicBrainzLimit)

	return err
}

func sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
