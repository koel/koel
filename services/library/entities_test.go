package library

import (
	"testing"

	"go.laravel.com/db"
)

func TestAWriteMissingARowIsRetriedButNotForever(t *testing.T) {
	missing := &db.NotFoundError{Table: "genres"}

	for failures, isWritten := range map[int]bool{1: true, writeAttempts: false} {
		attempts := 0
		err := retryConflicts(t.Context(), func() error {
			attempts++
			if attempts <= failures {
				return missing
			}

			return nil
		})

		if (err == nil) != isWritten || attempts > writeAttempts {
			t.Errorf("%d failures ended in %v after %d attempts", failures, err, attempts)
		}
	}
}
