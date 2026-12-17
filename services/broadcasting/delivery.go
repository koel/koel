package broadcasting

import (
	"context"
	"slices"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/repositories"
	"app/services"
	"app/services/eventstreams"
)

const (
	DeliveryTick = "deliver-broadcast-events"
	PruningTick  = "prune-broadcast-events"

	eventsPerQuery = 500
	// rowsPerLookup stays below the number of parameters every database takes.
	rowsPerLookup = 1000
)

// DeliverEvents has each web server look for new events twice a second while a browser is connected to it.
func DeliverEvents() laravel.Tick {
	return laravel.Tick{
		Name:  DeliveryTick,
		Every: 500 * time.Millisecond,
		When:  laravel.Host.IsServer,
		Run:   deliverNewEvents,
	}
}

// PruneEvents deletes the events that even a browser that reconnects no longer asks for.
func PruneEvents() laravel.Tick {
	return laravel.Tick{
		Name:   PruningTick,
		Every:  time.Minute,
		Jitter: 10 * time.Second,
		When:   laravel.Host.IsServer,
		Run: func(ctx context.Context) error {
			_, err := model.Query[models.BroadcastEvent]().
				WhereLt("created_at", date.Now(ctx).Add(-eventstreams.Retention)).
				Delete(ctx)

			return err
		},
	}
}

// Connect opens a stream that the caller closes. After a reconnect it starts with what the listener missed since their
// last position.
func Connect(ctx context.Context, listener eventstreams.Listener, last *eventstreams.Position) (*eventstreams.Stream, error) {
	hub := services.From(ctx).EventStreams
	stream := hub.Open(listener)

	var lastID int64
	if last != nil {
		lastID = last.Highest
	}

	if !hub.IsFollowing(lastID) {
		if err := hub.TakeTurn(func() error { return readNewEvents(ctx, hub) }); err != nil {
			stream.Close()

			return nil, err
		}
	}
	stream.Start(last)

	return stream, nil
}

func deliverNewEvents(ctx context.Context) error {
	hub := services.From(ctx).EventStreams

	return hub.TakeTurn(func() error {
		if hub.RestIfIdle() {
			return nil
		}

		return readNewEvents(ctx, hub)
	})
}

func deliverStoredEvent(ctx context.Context, eventID int64) error {
	hub := services.From(ctx).EventStreams

	return hub.TakeTurn(func() error {
		if !hub.IsFollowing(0) || hub.Position().HasPassed(eventID) {
			return nil
		}

		return readNewEvents(ctx, hub)
	})
}

func readNewEvents(ctx context.Context, hub *eventstreams.Hub) error {
	if !hub.IsFollowing(0) {
		return followEvents(ctx, hub)
	}

	for {
		position := hub.Position()
		events, err := repositories.GetBroadcastEventsAfter(ctx, position.Highest, position.Missing, eventsPerQuery)
		if err != nil {
			return err
		}

		now := date.Now(ctx)
		if err := checkAccess(ctx, hub.StreamsToCheck(events, now)); err != nil {
			return err
		}
		hub.Add(events, now)

		if len(events) < eventsPerQuery {
			return nil
		}
	}
}

// followEvents starts with the last minute's events, for browsers that were connected to another server or to this one
// before it restarted.
func followEvents(ctx context.Context, hub *eventstreams.Hub) error {
	now := date.Now(ctx)
	since := now.Add(-eventstreams.Retention)

	latestID, err := repositories.FindLatestBroadcastEventIDBefore(ctx, since)
	if err != nil {
		return err
	}

	events, err := repositories.GetBroadcastEventsSince(ctx, since)
	if err != nil {
		return err
	}

	hub.Follow(latestID)
	hub.Add(events, now)

	return nil
}

// checkAccess closes the streams whose token was revoked or expired, and has the others go by the organization their
// user is in now.
func checkAccess(ctx context.Context, streams []*eventstreams.Stream) error {
	now := date.Now(ctx)

	for batch := range slices.Chunk(streams, rowsPerLookup) {
		tokenIDs, userIDs := make([]int64, len(batch)), make([]int64, len(batch))
		for i, stream := range batch {
			listener := stream.Listener()
			tokenIDs[i], userIDs[i] = listener.TokenID, listener.User.ID
		}

		tokens, err := repositories.GetPersonalAccessTokensByIDs(ctx, tokenIDs)
		if err != nil {
			return err
		}

		users, err := repositories.GetUsersByIDs(ctx, userIDs)
		if err != nil {
			return err
		}

		for i, stream := range batch {
			token, hasToken := tokens[tokenIDs[i]]
			user, exists := users[userIDs[i]]

			if hasToken && exists && !token.IsExpired(now) {
				stream.SetUser(user)
			} else {
				stream.Close()
			}
		}
	}

	return nil
}
