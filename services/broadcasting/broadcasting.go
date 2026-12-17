// Package broadcasting sends live events to open browsers. They go through the broadcast_events table, because queue
// workers and console commands send events too, while the browsers are connected to the web servers.
package broadcasting

import (
	"context"
	"encoding/json/v2"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

const (
	libraryChanged = "library.changed"
	appUpdated     = "app.updated"
)

func SendToUser(ctx context.Context, user models.User, name string, payload any) error {
	return store(ctx, models.BroadcastEvent{UserID: &user.ID, Name: name}, payload)
}

// AnnounceLibraryChange makes the organization's open tabs reload what they show of its library.
func AnnounceLibraryChange(ctx context.Context, organizationID string) error {
	return store(ctx, models.BroadcastEvent{OrganizationID: &organizationID, Name: libraryChanged}, map[string]any{})
}

// AnnounceBuild tells every open tab, of every user, that the server runs another version.
func AnnounceBuild(ctx context.Context, build string) error {
	return store(ctx, models.BroadcastEvent{Name: appUpdated}, map[string]string{"build": build})
}

// RelayRemoteCommand sends a remote-control command from one of the user's browsers to their other ones.
func RelayRemoteCommand(ctx context.Context, user models.User, browser, name string, payload any) error {
	return store(ctx, models.BroadcastEvent{UserID: &user.ID, Name: name, Sender: &browser}, payload)
}

// ReachesBrowsersFromQueue reports whether work may go on the queue: a worker runs it and browsers hear back through
// live events. Otherwise it runs while the request waits.
func ReachesBrowsersFromQueue(ctx context.Context) bool {
	return config.From(ctx).Queue.Default != "sync" && ReachesBrowsers(ctx)
}

func ReachesBrowsers(ctx context.Context) bool {
	return services.From(ctx).SendsLiveEvents
}

// store waits for the transaction in progress, so nobody hears of a change that isn't there yet, or never will be.
func store(ctx context.Context, event models.BroadcastEvent, payload any) error {
	if !ReachesBrowsers(ctx) {
		return nil
	}

	encoded, err := json.Marshal(payload, json.Deterministic(true))
	if err != nil {
		return err
	}
	event.Payload = string(encoded)

	return db.AfterCommit(ctx, func(ctx context.Context) error {
		event.CreatedAt = date.Now(ctx)
		if err := model.Create(ctx, &event); err != nil {
			return err
		}

		laravel.Background(ctx, func(ctx context.Context) error { return deliverStoredEvent(ctx, event.ID) })

		return nil
	})
}
