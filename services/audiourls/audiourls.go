// Package audiourls signs short-lived links that play or download audio as a user, for players that can't send a
// token. Like PHP Koel, the links are signed without their origin, so they work behind any host or CDN.
package audiourls

import (
	"context"
	"net/url"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/urls"
)

const extraValidTime = 30 * time.Minute

func relativeSigner(ctx context.Context) *urls.Generator {
	app := config.From(ctx).App

	return &urls.Generator{
		Key:          app.Key,
		PreviousKeys: app.PreviousKeys,
		Ignore:       []string{"time"},
		Now:          func() time.Time { return date.Now(ctx) },
	}
}

// SignRelative signs the link for the playback time and half an hour more.
func SignRelative(ctx context.Context, path string, parameters url.Values, playback time.Duration) (string, error) {
	return relativeSigner(ctx).TemporarySignedURLUntil(path, date.Now(ctx).Add(playback+extraValidTime), parameters)
}

func HasValidRelativeSignature(ctx context.Context, link *url.URL) bool {
	return relativeSigner(ctx).Verify(link) == nil
}
