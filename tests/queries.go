package tests

import (
	"context"
	"sync/atomic"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

// CountQueries adds every query the application runs to the count.
func CountQueries(count *atomic.Int64) laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.QueryListener = func(context.Context, db.ExecutedQuery) { count.Add(1) }
	})
}
