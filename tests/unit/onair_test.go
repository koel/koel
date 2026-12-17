package unit_test

import (
	"context"
	"iter"
	"testing"

	"app/services/onair"
	"app/tests"
)

// studio plays what a test tells it to.
type studio struct {
	segments chan onair.Segment
	started  chan context.Context
	ended    chan struct{}
}

func newStudio() *studio {
	return &studio{segments: make(chan onair.Segment), started: make(chan context.Context, 10), ended: make(chan struct{}, 10)}
}

func (studio *studio) program() onair.Program {
	return onair.Program{BacklogSize: 5, Play: func(ctx context.Context, send func(onair.Segment)) {
		studio.started <- ctx
		defer func() { studio.ended <- struct{}{} }()

		for {
			select {
			case <-ctx.Done():
				return
			case segment, isPlaying := <-studio.segments:
				if !isPlaying {
					return
				}
				send(segment)
			}
		}
	}}
}

func (studio *studio) play(audio string) {
	studio.segments <- onair.Segment{Audio: []byte(audio)}
}

type listener struct {
	next func() (onair.Segment, bool)
	stop func()
}

func tuneIn(ctx context.Context, broadcasts *onair.Broadcasts, studio *studio) listener {
	next, stop := iter.Pull(broadcasts.TuneIn(ctx, "token", studio.program()))

	return listener{next: next, stop: stop}
}

func (listener listener) assertHears(t *testing.T, want ...string) {
	t.Helper()

	for _, audio := range want {
		if segment, isOnAir := listener.next(); !isOnAir || string(segment.Audio) != audio {
			t.Fatalf("heard %q instead of %q", segment.Audio, audio)
		}
	}
}

func (listener listener) assertHearsTheEnd(t *testing.T) {
	t.Helper()

	if segment, isOnAir := listener.next(); isOnAir {
		t.Fatalf("heard %q after the end", segment.Audio)
	}
}

func TestListenersShareAStationThatEndsWithTheLastOne(t *testing.T) {
	client, broadcasts, studio := tests.New(t), onair.NewBroadcasts(), newStudio()

	first := tuneIn(client.Context(), broadcasts, studio)
	go studio.play("one")
	first.assertHears(t, "one")
	studio.play("two")
	studio.play("three")
	first.assertHears(t, "two", "three")

	second := tuneIn(client.Context(), broadcasts, studio)
	second.assertHears(t, "three")
	studio.play("four")
	first.assertHears(t, "four")
	second.assertHears(t, "four")

	first.stop()
	studio.play("five")
	second.assertHears(t, "five")

	second.stop()
	<-studio.ended
	if len(studio.started) != 1 {
		t.Fatalf("the station started %d times", len(studio.started))
	}
}

func TestAStoppedOrFinishedStationEndsItsStreams(t *testing.T) {
	for name, end := range map[string]func(*onair.Broadcasts, *studio){
		"stopped":  func(broadcasts *onair.Broadcasts, _ *studio) { broadcasts.Stop("token") },
		"finished": func(_ *onair.Broadcasts, studio *studio) { close(studio.segments) },
	} {
		t.Run(name, func(t *testing.T) {
			client, broadcasts, studio := tests.New(t), onair.NewBroadcasts(), newStudio()
			listener := tuneIn(client.Context(), broadcasts, studio)
			go studio.play("one")
			listener.assertHears(t, "one")

			end(broadcasts, studio)
			<-studio.ended
			listener.assertHearsTheEnd(t)
			listener.stop()

			next := newStudio()
			again := tuneIn(client.Context(), broadcasts, next)
			go next.play("again")
			again.assertHears(t, "again")
			again.stop()
		})
	}
}

func TestADisconnectedListenerStopsHearing(t *testing.T) {
	client, broadcasts, studio := tests.New(t), onair.NewBroadcasts(), newStudio()
	ctx, disconnect := context.WithCancel(client.Context())
	listener := tuneIn(ctx, broadcasts, studio)
	go studio.play("one")
	listener.assertHears(t, "one")

	disconnect()

	listener.assertHearsTheEnd(t)
	<-studio.ended
}

func TestAListenerWhoFallsBehindDoesNotHoldUpTheOthers(t *testing.T) {
	client, broadcasts, studio := tests.New(t), onair.NewBroadcasts(), newStudio()
	slow, quick := tuneIn(client.Context(), broadcasts, studio), tuneIn(client.Context(), broadcasts, studio)
	go studio.play("start")
	slow.assertHears(t, "start")
	quick.assertHears(t, "start")

	for range 2000 {
		studio.play("more")
		quick.assertHears(t, "more")
	}

	slow.stop()
	quick.stop()
	<-studio.ended
}
