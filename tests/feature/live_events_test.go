package feature_test

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"iter"
	"net/http"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/events"
	"app/models"
	"app/services"
	"app/services/broadcasting"
	"app/services/eventstreams"
	"app/services/library"
	"app/services/tokens"
	"app/tests"
)

// longestWait only matters to a test that fails.
const longestWait = 10 * time.Second

// browser listens to live events the way an open connection does.
type browser struct {
	t      *testing.T
	client *laraveltest.Client
	token  models.PersonalAccessToken
	stream *eventstreams.Stream
	next   func() (eventstreams.Arrival, bool)
}

func connect(t *testing.T, client *laraveltest.Client, user models.User, last *eventstreams.Position) browser {
	t.Helper()

	token := client.Create(factories.PersonalAccessToken, func(token *models.PersonalAccessToken) {
		token.TokenableID = user.ID
	})

	listener := eventstreams.Listener{User: user, TokenID: token.ID, Browser: "laptop"}
	stream, err := broadcasting.Connect(client.Context(), listener, last)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(client.Context(), longestWait)
	next, stop := iter.Pull(stream.Arrivals(ctx))
	t.Cleanup(cancel)
	t.Cleanup(stop)
	t.Cleanup(stream.Close)

	return browser{t: t, client: client, token: token, stream: stream, next: next}
}

func (browser browser) receive() eventstreams.Arrival {
	browser.t.Helper()

	arrival, isOpen := browser.next()
	if !isOpen {
		browser.t.Fatal("the stream ended")
	}

	return arrival
}

func (browser browser) assertReceives(names ...string) {
	browser.t.Helper()

	for _, name := range names {
		if arrival := browser.receive(); arrival.Name != name {
			browser.t.Fatalf("received %s instead of %s", arrival.Name, name)
		}
	}
}

func (browser browser) assertEnded() {
	browser.t.Helper()

	if arrival, isOpen := browser.next(); isOpen {
		browser.t.Fatalf("still received %s", arrival.Name)
	}
}

func deliver(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	if err := client.Tick(broadcasting.DeliveryTick); err != nil {
		t.Fatal(err)
	}
}

func tell(t *testing.T, client *laraveltest.Client, user models.User, name string) {
	t.Helper()

	if err := broadcasting.SendToUser(client.Context(), user, name, map[string]any{}); err != nil {
		t.Fatal(err)
	}
}

func storeEventWithID(client *laraveltest.Client, user models.User, id int64, name string) {
	client.Create(factories.BroadcastEvent, func(event *models.BroadcastEvent) {
		event.ID, event.UserID, event.Name, event.CreatedAt = id, &user.ID, name, client.Now()
	})
}

func TestNothingIsStoredWhileLiveUpdatesAreOff(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	tell(t, client, user, "song.uploaded")
	client.ActingAs(&user).PostJSON("/api/remote-commands", map[string]string{"name": "SOCKET_PLAY_NEXT", "browser": "phone"}).
		AssertNoContent()

	client.AssertDatabaseEmpty("broadcast_events")
}

func TestAWriteThatStartsAgainIsAnnouncedOnce(t *testing.T) {
	attempts := 0
	conflicting := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = append(options.Listeners, laravel.ListenAtDispatch(
			func(context.Context, events.LibraryChanged) error {
				attempts++
				if attempts == 1 {
					return &db.NotFoundError{Table: "albums"}
				}

				return nil
			},
		))
	})
	client := tests.New(t, tests.WithLiveEvents, conflicting)
	leaving := colleagueOf(client, admin(client), enums.RoleUser)

	if err := library.HandOverScannedLibraryOf(client.Context(), leaving); err != nil {
		t.Fatal(err)
	}

	if changes := tests.EventsNamed(t, client, "library.changed"); attempts != 2 || len(changes) != 1 {
		t.Fatalf("%d attempts announced %d changes", attempts, len(changes))
	}
}

func TestAnEventWaitsForTheTransactionAroundIt(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	user := client.Create(factories.User)
	failure := errors.New("rolled back")

	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		if err := broadcasting.SendToUser(ctx, user, "song.uploaded", map[string]any{}); err != nil {
			return err
		}

		return failure
	})

	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
	client.AssertDatabaseEmpty("broadcast_events")
}

func TestRemoteCommandsAreStoredWithTheirSender(t *testing.T) {
	for name, test := range map[string]struct {
		body    string
		payload string
	}{
		"without data": {`{"name": "SOCKET_PLAY_NEXT", "browser": "phone"}`, "null"},
		"with data":    {`{"name": "SOCKET_PLAY_NEXT", "browser": "phone", "data": {"volume": [1, 1234567890]}}`, `{"volume":[1,1234567890]}`},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, tests.WithLiveEvents)
			user := client.Create(factories.User)

			client.ActingAs(&user).PostJSON("/api/remote-commands", jsontext.Value(test.body)).AssertNoContent()

			client.AssertDatabaseHas("broadcast_events", db.Values{
				"user_id": user.ID, "organization_id": nil, "name": "SOCKET_PLAY_NEXT", "payload": test.payload, "sender": "phone",
			})
		})
	}
}

func TestOnlyRemoteControlCommandsAreRelayed(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)

	acting := tests.LogIn(client)

	acting.PostJSON("/api/remote-commands", map[string]string{"name": "song.uploaded"}).AssertInvalid("name", "browser")
	acting.PostJSON("/api/remote-commands", map[string]string{"name": "SOCKET_" + strings.Repeat("A", 300), "browser": "phone"}).
		AssertInvalid("name")
	acting.PostJSON("/api/remote-commands", map[string]string{"name": "SOCKET_A", "browser": "phone", "data": strings.Repeat("a", 256<<10)}).
		AssertStatus(http.StatusRequestEntityTooLarge)

	client.AssertDatabaseEmpty("broadcast_events")
}

func TestABrowserHearsOnlyWhatIsMeantForIt(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	ctx := client.Context()
	user, outsider := client.Create(factories.User), client.Create(factories.User)
	listening := connect(t, client, user, nil)
	listening.assertReceives("connected")

	tell(t, client, outsider, "for the outsider")
	for _, organizationID := range []string{outsider.OrganizationID, user.OrganizationID} {
		if err := broadcasting.AnnounceLibraryChange(ctx, organizationID); err != nil {
			t.Fatal(err)
		}
	}
	for _, sender := range []string{"laptop", "phone"} {
		if err := broadcasting.RelayRemoteCommand(ctx, user, sender, "SOCKET_FROM_"+sender, nil); err != nil {
			t.Fatal(err)
		}
	}
	client.Create(factories.BroadcastEvent, func(event *models.BroadcastEvent) { event.Name = "for everyone" })
	deliver(t, client)

	if change := listening.receive(); change.Name != "library.changed" || *change.OrganizationID != user.OrganizationID {
		t.Errorf("heard %+v", change)
	}
	listening.assertReceives("SOCKET_FROM_phone", "for everyone")
}

func TestAnEventStoredByThisServerArrivesWithoutWaitingForTheTick(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	user := client.Create(factories.User)
	listening := connect(t, client, user, nil)
	listening.assertReceives("connected")

	tell(t, client, user, "at once")

	listening.assertReceives("at once")
}

func TestAReconnectingBrowserGetsWhatItMissed(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	user := client.Create(factories.User)
	client.Create(factories.BroadcastEvent, func(event *models.BroadcastEvent) {
		event.Name, event.CreatedAt = "too old", client.Now().Add(-2*time.Minute)
	})

	first := connect(t, client, user, nil)
	greeting := first.receive()
	first.stream.Close()
	start, _ := eventstreams.ParsePosition(greeting.Position)

	tell(t, client, user, "one")
	tell(t, client, user, "two")
	second := connect(t, client, user, &start)
	deliver(t, client)
	one := second.receive()
	second.assertReceives("two")

	seen, _ := eventstreams.ParsePosition(one.Position)
	third := connect(t, client, user, &seen)
	third.assertReceives("two")

	tell(t, client, user, "three")
	deliver(t, client)
	third.assertReceives("three")
	second.assertReceives("three")
}

func TestAnEventThatBecomesVisibleLateIsHeardOnce(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	user := client.Create(factories.User)
	storeEventWithID(client, user, 100, "first")
	client.Travel(2 * time.Minute)
	listening := connect(t, client, user, nil)
	listening.assertReceives("connected")

	storeEventWithID(client, user, 103, "103")
	deliver(t, client)
	early := listening.receive()
	if early.Position != "103-101,102" {
		t.Fatalf("the position is %s", early.Position)
	}

	storeEventWithID(client, user, 101, "101")
	storeEventWithID(client, user, 104, "104")
	deliver(t, client)
	deliver(t, client)
	listening.assertReceives("101", "104")

	position, _ := eventstreams.ParsePosition(early.Position)
	reconnected := connect(t, client, user, &position)
	reconnected.assertReceives("101", "104")

	client.Travel(11 * time.Second)
	storeEventWithID(client, user, 105, "105")
	deliver(t, client)
	if latest := listening.receive(); latest.Position != "105" {
		t.Errorf("still waiting at %s", latest.Position)
	}
}

func TestAPositionAheadOfTheDatabaseStartsOver(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	user := client.Create(factories.User)

	listening := connect(t, client, user, &eventstreams.Position{Highest: 1 << 40})
	listening.assertReceives("connected")

	tell(t, client, user, "after the reset")
	deliver(t, client)
	listening.assertReceives("after the reset")
}

func TestABurstOfEventsArrivesAtOnce(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	user := client.Create(factories.User)
	listening := connect(t, client, user, nil)
	listening.assertReceives("connected")

	client.InsertMany(1001, factories.BroadcastEvent, func(event *models.BroadcastEvent) {
		event.UserID, event.CreatedAt = &user.ID, client.Now()
	})
	deliver(t, client)

	for range 1001 {
		listening.receive()
	}
}

func TestAStreamEndsWithTheAccessOfItsToken(t *testing.T) {
	for name, revoke := range map[string]func(client *laraveltest.Client, token models.PersonalAccessToken) error{
		"revoked": func(client *laraveltest.Client, token models.PersonalAccessToken) error {
			return model.Delete(client.Context(), &token)
		},
		"expired": func(client *laraveltest.Client, token models.PersonalAccessToken) error {
			return model.Update(client.Context(), &token, map[string]any{"expires_at": client.Now().Add(-time.Second)})
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, tests.WithLiveEvents)
			user := client.Create(factories.User)
			listening, other := connect(t, client, user, nil), connect(t, client, user, nil)
			listening.assertReceives("connected")
			other.assertReceives("connected")
			deliver(t, client)

			if err := revoke(client, listening.token); err != nil {
				t.Fatal(err)
			}
			tell(t, client, user, "secret")
			deliver(t, client)

			listening.assertEnded()
			other.assertReceives("secret")
		})
	}
}

func TestASilentStreamEndsWithinAMinuteOfItsToken(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	listening := connect(t, client, client.Create(factories.User), nil)
	listening.assertReceives("connected")
	deliver(t, client)

	if err := model.Delete(client.Context(), &listening.token); err != nil {
		t.Fatal(err)
	}
	client.Travel(time.Minute)
	deliver(t, client)

	listening.assertEnded()
}

func TestAUserWhoChangesOrganizationHearsOnlyTheNewOne(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	user, host := client.Create(factories.User), client.Create(factories.User)
	listening := connect(t, client, user, nil)
	listening.assertReceives("connected")
	deliver(t, client)
	left := user.OrganizationID

	if err := model.Update(client.Context(), &user, map[string]any{"organization_id": host.OrganizationID}); err != nil {
		t.Fatal(err)
	}
	for _, organizationID := range []string{left, host.OrganizationID} {
		if err := broadcasting.AnnounceLibraryChange(client.Context(), organizationID); err != nil {
			t.Fatal(err)
		}
	}
	deliver(t, client)

	if change := listening.receive(); *change.OrganizationID != host.OrganizationID {
		t.Error("heard about the organization the user left")
	}
}

func TestABrowserThatStopsReadingIsLetGo(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	user := client.Create(factories.User)
	stalled := connect(t, client, user, nil)
	stalled.assertReceives("connected")

	tell(t, client, user, "unread")
	deliver(t, client)
	client.Travel(2 * time.Minute)
	deliver(t, client)

	stalled.assertEnded()
}

func TestTheDatabaseIsLeftAloneWhileNobodyListens(t *testing.T) {
	var queries atomic.Int64
	client := tests.New(t, tests.WithLiveEvents, tests.CountQueries(&queries))
	connect(t, client, client.Create(factories.User), nil).stream.Close()
	queries.Store(0)

	deliver(t, client)

	if count := queries.Load(); count != 0 {
		t.Errorf("%d queries", count)
	}
}

func TestOldEventsArePruned(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	user := client.Create(factories.User)
	tell(t, client, user, "old")
	client.Travel(50 * time.Second)
	tell(t, client, user, "recent")
	client.Travel(20 * time.Second)

	if err := client.Tick(broadcasting.PruningTick); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("broadcast_events", 1).AssertDatabaseHas("broadcast_events", db.Values{"name": "recent"})
}

func TestTheEventsEndpointStreamsUntilTheTokenIsRevoked(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	user := client.Create(factories.User)
	token, err := tokens.Issue(client.Context(), user, tokens.EveryAbility)
	if err != nil {
		t.Fatal(err)
	}
	acting := client.WithToken(token)
	acting.GetJSON("/api/events").AssertStatus(http.StatusBadRequest)

	streamed := make(chan string, 1)
	go func() {
		response := acting.WithHeader("Last-Event-ID", "gibberish").Get("/api/events?browser=laptop")
		response.AssertHeader("Content-Type", "text/event-stream")
		streamed <- response.Body
	}()
	hub := services.From(client.Context()).EventStreams
	for deadline := time.Now().Add(longestWait); !hub.IsFollowing(0); {
		if time.Now().After(deadline) {
			t.Fatal("the stream never opened")
		}
		runtime.Gosched()
	}

	if err := tokens.DeleteByPlainText(client.Context(), token); err != nil {
		t.Fatal(err)
	}
	client.Travel(time.Minute)
	deliver(t, client)

	if body := <-streamed; body != "event: connected\ndata: {}\nid: 0\n\n" {
		t.Errorf("streamed %q", body)
	}
	acting.WithHeader("Accept", "text/event-stream").Get("/api/events?browser=laptop").AssertUnauthorized()
}
