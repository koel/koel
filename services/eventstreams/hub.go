// Package eventstreams hands live events to the browsers connected to this server.
package eventstreams

import (
	"maps"
	"slices"
	"sync"
	"time"

	"app/models"
)

const (
	// Retention is how long an event stays around for a browser that reconnects or reads slowly.
	Retention = time.Minute

	// patience is how long an ID that was skipped may still turn up.
	patience = 10 * time.Second
	// mostSkippedAtOnce and mostMissing keep a jump in the IDs from making a long list to look for.
	mostSkippedAtOnce = 20
	mostMissing       = 100
)

// Arrival is an event with the position of a browser that has received it.
type Arrival struct {
	models.BroadcastEvent
	Position string
}

// Hub remembers the events of the last minute in the order they came in. An open stream is only a place in that list,
// so a slow browser takes no memory and holds up nobody.
type Hub struct {
	// turn is held while somebody reads new events from the database, and mutex while the fields below change.
	turn  sync.Mutex
	mutex sync.Mutex

	streams         map[*Stream]bool
	accessCheckedAt time.Time

	isFollowing bool
	highest     int64
	// missing holds the skipped IDs with the time they were first missed.
	missing map[int64]time.Time

	recent []remembered
	// forgotten is how many events came in before the first one in recent.
	forgotten int
}

type remembered struct {
	Arrival
	arrivedAt time.Time
}

func NewHub() *Hub {
	return &Hub{streams: map[*Stream]bool{}, missing: map[int64]time.Time{}}
}

// TakeTurn runs read while no other read runs.
func (hub *Hub) TakeTurn(read func() error) error {
	hub.turn.Lock()
	defer hub.turn.Unlock()

	return read()
}

// Open registers a stream, which gets nothing before Start.
func (hub *Hub) Open(listener Listener) *Stream {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	stream := &Stream{hub: hub, listener: listener, wake: make(chan struct{}, 1)}
	hub.streams[stream] = true

	return stream
}

// ConnectedUserIDs are the users with a stream open on this server, each once.
func (hub *Hub) ConnectedUserIDs() []int64 {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	connected := map[int64]bool{}
	for stream := range hub.streams {
		connected[stream.listener.User.ID] = true
	}

	return slices.Collect(maps.Keys(connected))
}

// RestIfIdle stops following new events, and returns true, when no stream is open.
func (hub *Hub) RestIfIdle() bool {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	if len(hub.streams) > 0 {
		return false
	}

	hub.isFollowing, hub.highest, hub.recent, hub.forgotten = false, 0, nil, 0
	clear(hub.missing)

	return true
}

// Follow starts following the events after the ID.
func (hub *Hub) Follow(afterID int64) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	hub.isFollowing, hub.highest = true, afterID
}

// IsFollowing reports whether the hub follows new events and has come as far as the ID.
func (hub *Hub) IsFollowing(eventID int64) bool {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	return hub.isFollowing && eventID <= hub.highest
}

func (hub *Hub) Position() Position {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	return hub.position()
}

func (hub *Hub) position() Position {
	return Position{Highest: hub.highest, Missing: slices.Sorted(maps.Keys(hub.missing))}
}

// StreamsToCheck are the open streams that the events may reach. About once a minute they are all of them, so a stream
// that hears nothing doesn't outlive its token either.
func (hub *Hub) StreamsToCheck(events []models.BroadcastEvent, now time.Time) []*Stream {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	if now.Sub(hub.accessCheckedAt) >= time.Minute {
		hub.accessCheckedAt = now

		return slices.Collect(maps.Keys(hub.streams))
	}

	var reached []*Stream
	for stream := range hub.streams {
		mayReach := func(event models.BroadcastEvent) bool {
			return event.UserID == nil || *event.UserID == stream.listener.User.ID
		}
		if slices.ContainsFunc(events, mayReach) {
			reached = append(reached, stream)
		}
	}

	return reached
}

// Add hands the events to the open streams, and forgets what is too old.
func (hub *Hub) Add(events []models.BroadcastEvent, now time.Time) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	hub.forget(now)
	if len(events) == 0 {
		return
	}

	for _, event := range events {
		hub.advance(event.ID, now)
		hub.recent = append(hub.recent, remembered{Arrival{event, hub.position().String()}, now})
	}

	for stream := range hub.streams {
		stream.wakeUp()
	}
}

func (hub *Hub) forget(now time.Time) {
	maps.DeleteFunc(hub.missing, func(_ int64, since time.Time) bool { return now.Sub(since) > patience })

	tooOld := 0
	for tooOld < len(hub.recent) && now.Sub(hub.recent[tooOld].arrivedAt) > Retention {
		tooOld++
	}
	hub.recent = slices.Delete(hub.recent, 0, tooOld)
	hub.forgotten += tooOld
}

func (hub *Hub) advance(eventID int64, now time.Time) {
	if eventID <= hub.highest {
		delete(hub.missing, eventID)

		return
	}

	for skipped := max(hub.highest+1, eventID-mostSkippedAtOnce); skipped < eventID; skipped++ {
		hub.missing[skipped] = now
	}
	hub.highest = eventID

	if excess := len(hub.missing) - mostMissing; excess > 0 {
		for _, id := range slices.Sorted(maps.Keys(hub.missing))[:excess] {
			delete(hub.missing, id)
		}
	}
}
