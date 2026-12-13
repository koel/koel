package support

import (
	"context"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/urls"
)

// PathSigner signs and verifies paths without their origin, as PHP Koel does, so a link works behind any host or CDN.
func PathSigner(ctx context.Context, ignoredParameters ...string) *urls.Generator {
	app := config.From(ctx).App

	return &urls.Generator{
		Key:          app.Key,
		PreviousKeys: app.PreviousKeys,
		Ignore:       ignoredParameters,
		Now:          func() time.Time { return date.Now(ctx) },
	}
}
