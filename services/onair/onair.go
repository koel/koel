// Package onair sends the audio of playlist radios to their listeners. A station runs only while somebody listens,
// and every listener gets the same audio.
package onair

import (
	"context"
	"iter"
	"sync"

	laravel "go.laravel.com"
)

// segmentsPerListener is how far a listener may fall behind. After that it misses audio instead of holding up the rest.
const segmentsPerListener = 1024

// Segment is audio with the title of the song it belongs to.
type Segment struct {
	Audio []byte
	Title string
}

// Program plays a station, giving its audio to send, until it's over or ctx ends as nobody listens anymore.
type Program struct {
	// BacklogSize is how many bytes of what played last a new listener gets at once, so playback starts right away.
	BacklogSize int
	Play        func(ctx context.Context, send func(segment Segment))
}

// Broadcasts are the stations on air, by their secret token.
type Broadcasts struct {
	mutex sync.Mutex
	onAir map[string]*station
}

type station struct {
	listeners   map[chan Segment]bool
	backlog     []Segment
	backlogSize int
	isOver      context.Context
	end         context.CancelFunc
}

func NewBroadcasts() *Broadcasts {
	return &Broadcasts{onAir: map[string]*station{}}
}

// TuneIn listens to the station until it or ctx ends, starting it with the program when it isn't on air yet.
func (broadcasts *Broadcasts) TuneIn(ctx context.Context, token string, program Program) iter.Seq[Segment] {
	return func(yield func(Segment) bool) {
		station, backlog, live := broadcasts.join(ctx, token, program)
		defer broadcasts.leave(token, station, live)

		for _, segment := range backlog {
			if !yield(segment) {
				return
			}
		}

		for {
			select {
			case <-ctx.Done():
				return
			case segment, isOnAir := <-live:
				if !isOnAir || !yield(segment) {
					return
				}
			}
		}
	}
}

// Stop ends the station, and with it every stream from its link.
func (broadcasts *Broadcasts) Stop(token string) {
	broadcasts.mutex.Lock()
	defer broadcasts.mutex.Unlock()

	if station := broadcasts.onAir[token]; station != nil {
		broadcasts.takeOffAir(token, station)
	}
}

func (broadcasts *Broadcasts) join(ctx context.Context, token string, program Program) (*station, []Segment, chan Segment) {
	broadcasts.mutex.Lock()
	defer broadcasts.mutex.Unlock()

	joined := broadcasts.onAir[token]
	if joined == nil {
		joined = &station{listeners: map[chan Segment]bool{}}
		joined.isOver, joined.end = context.WithCancel(context.Background())
		broadcasts.onAir[token] = joined

		laravel.Background(ctx, func(ctx context.Context) error {
			broadcasts.run(ctx, token, joined, program)

			return nil
		})
	}

	live := make(chan Segment, segmentsPerListener)
	joined.listeners[live] = true

	return joined, joined.backlog[:len(joined.backlog):len(joined.backlog)], live
}

func (broadcasts *Broadcasts) leave(token string, station *station, live chan Segment) {
	broadcasts.mutex.Lock()
	defer broadcasts.mutex.Unlock()

	delete(station.listeners, live)
	if len(station.listeners) == 0 {
		broadcasts.takeOffAir(token, station)
	}
}

// takeOffAir leaves alone a newer station that took over the token.
func (broadcasts *Broadcasts) takeOffAir(token string, station *station) {
	station.end()
	if broadcasts.onAir[token] == station {
		delete(broadcasts.onAir, token)
	}
}

func (broadcasts *Broadcasts) run(ctx context.Context, token string, station *station, program Program) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(station.isOver, cancel)()

	defer func() {
		broadcasts.mutex.Lock()
		defer broadcasts.mutex.Unlock()

		broadcasts.takeOffAir(token, station)
		for live := range station.listeners {
			close(live)
		}
		clear(station.listeners)
	}()

	program.Play(ctx, func(segment Segment) {
		broadcasts.mutex.Lock()
		defer broadcasts.mutex.Unlock()

		station.remember(segment, program.BacklogSize)
		for live := range station.listeners {
			select {
			case live <- segment:
			default:
			}
		}
	})
}

func (station *station) remember(segment Segment, limit int) {
	station.backlog = append(station.backlog, segment)
	station.backlogSize += len(segment.Audio)

	for station.backlogSize > limit && len(station.backlog) > 1 {
		station.backlogSize -= len(station.backlog[0].Audio)
		station.backlog = station.backlog[1:]
	}
}
