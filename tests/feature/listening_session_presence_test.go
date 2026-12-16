package feature_test

import (
	"slices"
	"testing"
	"time"

	"app/models"
	"app/services"
	"app/services/eventstreams"
	"app/services/listeningsessions"
)

func (listeners listeners) trackPresence() {
	listeners.t.Helper()

	if err := listeners.Tick(listeningsessions.PresenceTick); err != nil {
		listeners.t.Fatal(err)
	}
}

func (listeners listeners) assertConnected(member models.User, isConnected bool) {
	listeners.t.Helper()

	members := listeners.read(listeners.host).Members
	shown := slices.IndexFunc(members, func(shown listeningSessionMember) bool { return shown.ID == *member.PublicID })
	if shown < 0 || members[shown].IsConnected != isConnected {
		listeners.t.Fatalf("user %d isn't shown as connected: %v", member.ID, isConnected)
	}
}

func listenTogetherConnected(t *testing.T) (listeners, browser) {
	t.Helper()

	listeners := listenTogether(t)
	listeners.join(listeners.guest)
	connect(t, listeners.Client, listeners.host, nil)
	guest := connect(t, listeners.Client, listeners.guest, nil)
	listeners.trackPresence()
	listeners.forgetEvents()

	return listeners, guest
}

func TestAMemberWithNoBrowserLeftShowsAsAwayAfterAWhile(t *testing.T) {
	listeners, guest := listenTogetherConnected(t)
	listeners.assertConnected(listeners.guest, true)

	guest.stream.Close()
	listeners.Travel(5 * time.Second)
	listeners.trackPresence()
	listeners.assertConnected(listeners.guest, true)
	listeners.assertHeard("listening_session.updated")

	listeners.Travel(5 * time.Second)
	listeners.trackPresence()
	listeners.assertConnected(listeners.guest, false)
	listeners.assertHeard("listening_session.updated", listeners.host, listeners.guest)
}

func TestAReloadedPageKeepsItsMemberConnected(t *testing.T) {
	listeners, guest := listenTogetherConnected(t)

	guest.stream.Close()
	listeners.Travel(5 * time.Second)
	listeners.trackPresence()
	connect(t, listeners.Client, listeners.guest, nil)
	listeners.Travel(5 * time.Second)
	listeners.trackPresence()

	listeners.assertConnected(listeners.guest, true)
	listeners.assertHeard("listening_session.updated")
}

func TestAMemberStaysConnectedWhileAnyOfTheirBrowsersIs(t *testing.T) {
	listeners, guest := listenTogetherConnected(t)
	connect(t, listeners.Client, listeners.guest, nil)

	guest.stream.Close()
	listeners.Travel(10 * time.Second)
	listeners.trackPresence()

	listeners.assertConnected(listeners.guest, true)
	listeners.assertHeard("listening_session.updated")
}

func TestAMemberWhoComesBackIsAnnounced(t *testing.T) {
	listeners, guest := listenTogetherConnected(t)
	guest.stream.Close()
	listeners.Travel(10 * time.Second)
	listeners.trackPresence()
	listeners.forgetEvents()

	connect(t, listeners.Client, listeners.guest, nil)
	listeners.trackPresence()

	listeners.assertConnected(listeners.guest, true)
	listeners.assertHeard("listening_session.updated", listeners.host, listeners.guest)
}

func TestAMemberConnectedToAnotherServerShowsAsAwayOnceTheyLeaveIt(t *testing.T) {
	listeners := listenTogether(t)
	listeners.join(listeners.guest)
	streams := &services.From(listeners.Context()).EventStreams
	thisServer, otherServer := *streams, eventstreams.NewHub()
	connect(t, listeners.Client, listeners.host, nil)
	*streams = otherServer
	guest := connect(t, listeners.Client, listeners.guest, nil)
	listeners.forgetEvents()

	for range 3 {
		listeners.Travel(5 * time.Second)
		*streams = otherServer
		listeners.trackPresence()
		*streams = thisServer
		listeners.trackPresence()
	}
	listeners.assertConnected(listeners.guest, true)
	listeners.assertHeard("listening_session.updated")

	guest.stream.Close()
	listeners.Travel(10 * time.Second)
	listeners.trackPresence()

	listeners.assertConnected(listeners.guest, false)
	listeners.assertHeard("listening_session.updated", listeners.host, listeners.guest)
}

func TestAMemberWhoJustJoinedShowsAsConnected(t *testing.T) {
	listeners := listenTogether(t)
	listeners.join(listeners.guest)
	listeners.assertConnected(listeners.guest, true)
	listeners.forgetEvents()

	connect(t, listeners.Client, listeners.host, nil)
	connect(t, listeners.Client, listeners.guest, nil)
	listeners.trackPresence()

	listeners.assertHeard("listening_session.updated")
}

func TestAnAwayMemberWhoOpensTheSessionAgainIsAnnounced(t *testing.T) {
	listeners, guest := listenTogetherConnected(t)
	guest.stream.Close()
	listeners.Travel(10 * time.Second)
	listeners.trackPresence()
	listeners.forgetEvents()

	listeners.join(listeners.guest)
	connect(t, listeners.Client, listeners.guest, nil)
	listeners.trackPresence()

	listeners.assertConnected(listeners.guest, true)
	listeners.assertHeard("listening_session.updated", listeners.host, listeners.guest)
}
