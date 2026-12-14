package songstorage

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"go.laravel.com/cache"
)

func TestALongCopyStaysLockedUntilItEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := cache.New(cache.NewMemoryStore(), "")
		lock := store.Lock("copy", copyLockTime)

		err := lock.BlockRun(t.Context(), 0, func(ctx context.Context) error {
			return keepLocked(ctx, lock, func() error {
				time.Sleep(20 * copyLockTime)
				if isFree, err := store.Lock("copy", copyLockTime).Acquire(ctx); isFree || err != nil {
					t.Errorf("another copy may start: %v", err)
				}

				return nil
			})
		})
		if err != nil {
			t.Fatal(err)
		}

		if isLocked, err := lock.IsLocked(t.Context()); isLocked || err != nil {
			t.Fatalf("the copy stays locked: %v", err)
		}
	})
}
