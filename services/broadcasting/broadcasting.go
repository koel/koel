// Package broadcasting sends live events to open browsers.
package broadcasting

import (
	"context"

	"go.laravel.com/broadcast"
	"go.laravel.com/config"

	"app/models"
	"app/services"
)

const libraryChanged = "library.changed"

func SendToUser(ctx context.Context, user models.User, name string, payload any) error {
	publicID := ""
	if user.PublicID != nil {
		publicID = *user.PublicID
	}

	return broadcast.SendNow(ctx, broadcast.Private("user."+publicID), name, payload)
}

// AnnounceLibraryChange makes the organization's open tabs reload what they show of its library.
func AnnounceLibraryChange(ctx context.Context, organizationID string) error {
	return broadcast.SendNow(ctx, broadcast.Private("organization."+organizationID), libraryChanged, map[string]any{})
}

// ReachesBrowsersFromQueue reports whether work may go on the queue: a worker runs it and browsers hear back through
// broadcasts. Otherwise it runs while the request waits.
func ReachesBrowsersFromQueue(ctx context.Context) bool {
	cfg := config.From(ctx)
	connection := cfg.Broadcasting.Connection
	reachesBrowsers := services.From(ctx).BroadcastClient.UsesServerSentEvents() ||
		connection != "log" && connection != "discard" && connection != ""

	return cfg.Queue.Default != "sync" && reachesBrowsers
}
