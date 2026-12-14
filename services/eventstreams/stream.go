package eventstreams

import (
	"context"
	"iter"

	"app/models"
)

const connected = "connected"

// Listener is the browser a stream is for, with the access token it connected with.
type Listener struct {
	User    models.User
	TokenID int64
	Browser string
}

// Stream is one browser's open connection. The hub's mutex guards its fields.
type Stream struct {
	hub      *Hub
	listener Listener
	// next counts the events since the hub started following them.
	next     int
	resumed  *Position
	greeting *Arrival
	isClosed bool
	wake     chan struct{}
}

// Start has a browser go on from its last position. One without a position, or with one from a database that has since
// been replaced, starts from now, and first gets the position to go on from in case nothing else reaches it before it
// reconnects.
func (stream *Stream) Start(last *Position) {
	hub := stream.hub
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	if last != nil && last.Highest <= hub.highest {
		stream.next, stream.resumed = hub.forgotten, last

		return
	}

	greeting := models.BroadcastEvent{Name: connected, Payload: "{}"}
	stream.next, stream.greeting = hub.forgotten+len(hub.recent), &Arrival{greeting, hub.position().String()}
}

// Arrivals waits for the listener's events until ctx ends, the stream is closed or the browser is too far behind.
func (stream *Stream) Arrivals(ctx context.Context) iter.Seq[Arrival] {
	return func(yield func(Arrival) bool) {
		for {
			arrival, isOpen := stream.takeNext()
			if !isOpen {
				return
			}

			if arrival != nil {
				if !yield(*arrival) {
					return
				}

				continue
			}

			select {
			case <-ctx.Done():
				return
			case <-stream.wake:
			}
		}
	}
}

// takeNext returns no arrival when there's nothing new.
func (stream *Stream) takeNext() (arrival *Arrival, isOpen bool) {
	hub := stream.hub
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	if stream.isClosed || stream.next < hub.forgotten {
		return nil, false
	}

	if greeting := stream.greeting; greeting != nil {
		stream.greeting = nil

		return greeting, true
	}

	for stream.next < hub.forgotten+len(hub.recent) {
		candidate := hub.recent[stream.next-hub.forgotten].Arrival
		stream.next++

		hasReceived := stream.resumed != nil && stream.resumed.HasPassed(candidate.ID)
		if !hasReceived && candidate.IsForBrowser(stream.listener.User, stream.listener.Browser) {
			return &candidate, true
		}
	}

	return nil, true
}

func (stream *Stream) Listener() Listener {
	stream.hub.mutex.Lock()
	defer stream.hub.mutex.Unlock()

	return stream.listener
}

// SetUser has the stream go by what the user may hear now.
func (stream *Stream) SetUser(user models.User) {
	stream.hub.mutex.Lock()
	defer stream.hub.mutex.Unlock()

	stream.listener.User = user
}

func (stream *Stream) Close() {
	stream.hub.mutex.Lock()
	defer stream.hub.mutex.Unlock()

	stream.isClosed = true
	delete(stream.hub.streams, stream)
	stream.wakeUp()
}

func (stream *Stream) wakeUp() {
	select {
	case stream.wake <- struct{}{}:
	default:
	}
}
