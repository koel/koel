package feature_test

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/listeningsessions"
	"app/services/users"
	"app/tests"
)

type listeningSession struct {
	Token          string  `json:"token"`
	Code           string  `json:"code"`
	CurrentSongID  *string `json:"current_song_id"`
	AnchorPosition float64 `json:"anchor_position"`
	AnchoredAt     int64   `json:"anchored_at"`
	IsPlaying      bool    `json:"is_playing"`
	Version        int64   `json:"version"`
	ServerTime     int64   `json:"server_time"`
	Songs          []struct {
		ID                 string `json:"id"`
		OnlyThroughSession bool   `json:"only_through_session"`
	} `json:"songs"`
	Members []listeningSessionMember `json:"members"`
}

type listeningSessionMember struct {
	ID          string `json:"id"`
	IsHost      bool   `json:"is_host"`
	IsConnected bool   `json:"is_connected"`
}

// listeners are a host, who has a session with three private songs, and a guest of their organization.
type listeners struct {
	*laraveltest.Client
	t     *testing.T
	host  models.User
	guest models.User
	songs []models.Song
	path  string
}

const songLength = 200

func listenTogether(t *testing.T, with ...laraveltest.Option) listeners {
	t.Helper()

	client := tests.Plus(tests.New(t, append(with, tests.WithLiveEvents)...))
	client.Freeze()
	host := client.Create(factories.User)
	listeners := listeners{
		Client: client,
		t:      t,
		host:   host,
		guest:  client.Create(factories.User.State(factories.InOrganizationOf(host))),
		songs: client.CreateMany(3, factories.Song.State(factories.OwnedBy(host)), func(song *models.Song) {
			song.Length = songLength
		}),
	}
	listeners.path = "/api/listening-sessions/" + listeners.start(host, 0, listeners.songs...).Token

	return listeners
}

func (listeners listeners) start(host models.User, position float64, songs ...models.Song) listeningSession {
	return listeners.ActingAs(&host).
		PostJSON("/api/listening-sessions", map[string]any{
			"songs":        songIDs(songs...),
			"current_song": songs[0].ID,
			"position":     position,
			"is_playing":   true,
		}).
		AssertCreated().
		JSON[listeningSession]()
}

func (listeners listeners) join(user models.User) listeningSession {
	return listeners.ActingAs(&user).PostJSON(listeners.path+"/members", nil).AssertOK().JSON[listeningSession]()
}

func (listeners listeners) read(user models.User) listeningSession {
	return listeners.ActingAs(&user).GetJSON(listeners.path).AssertOK().JSON[listeningSession]()
}

func (listeners listeners) change(user models.User, method, path string, input map[string]any) int64 {
	acting := listeners.ActingAs(&user)
	send := acting.PutJSON
	if method == http.MethodPost {
		send = acting.PostJSON
	}

	return send(listeners.path+path, input).AssertOK().JSON[struct {
		Version int64 `json:"version"`
	}]().Version
}

func (listeners listeners) play(user models.User, song models.Song, changes map[string]any) int64 {
	input := map[string]any{"song": song.ID, "position": 0, "is_playing": true}
	maps.Copy(input, changes)

	return listeners.change(user, http.MethodPut, "/playback", input)
}

func (listeners listeners) endSong(user models.User, song models.Song, playedLength any) int64 {
	return listeners.change(user, http.MethodPost, "/song-ends", map[string]any{"song": song.ID, "played_length": playedLength})
}

func (listeners listeners) assertPlays(song models.Song) {
	listeners.t.Helper()

	if session := listeners.read(listeners.host); *session.CurrentSongID != song.ID || !session.IsPlaying {
		listeners.t.Fatalf("plays %s: %v, instead of %s", *session.CurrentSongID, session.IsPlaying, song.ID)
	}
}

func (listeners listeners) heard(name string) []int64 {
	var userIDs []int64
	for _, event := range tests.EventsNamed(listeners.t, listeners.Client, name) {
		userIDs = append(userIDs, *event.UserID)
	}
	slices.Sort(userIDs)

	return userIDs
}

func (listeners listeners) forgetEvents() {
	if _, err := model.Query[models.BroadcastEvent]().Delete(listeners.Context()); err != nil {
		listeners.t.Fatal(err)
	}
}

func (listeners listeners) assertHeard(name string, users ...models.User) {
	listeners.t.Helper()

	var expected []int64
	for _, user := range users {
		expected = append(expected, user.ID)
	}

	if heard := listeners.heard(name); !slices.Equal(heard, expected) {
		listeners.t.Fatalf("%s reached users %v instead of %v", name, heard, expected)
	}
}

func (listeners listeners) assertHeardOfEndByHost(byHost bool) {
	listeners.t.Helper()

	for _, event := range tests.EventsNamed(listeners.t, listeners.Client, "listening_session.ended") {
		if strings.Contains(event.Payload, `"by_host":true`) != byHost {
			listeners.t.Fatalf("user %d heard of the end as %s", *event.UserID, event.Payload)
		}
	}
}

func songIDs(songs ...models.Song) []string {
	ids := make([]string, len(songs))
	for i, song := range songs {
		ids[i] = song.ID
	}

	return ids
}

func queuedIDs(session listeningSession) []string {
	ids := make([]string, len(session.Songs))
	for i, song := range session.Songs {
		ids[i] = song.ID
	}

	return ids
}

func TestListeningTogetherNeedsPlus(t *testing.T) {
	tests.LogIn(tests.New(t, tests.WithLiveEvents)).PostJSON("/api/listening-sessions", nil).AssertNotFound()
}

func TestASessionNeedsLiveUpdates(t *testing.T) {
	tests.LogIn(tests.Plus(tests.New(t))).PostJSON("/api/listening-sessions", nil).AssertStatus(http.StatusServiceUnavailable)
}

func TestTheAppIsToldWhetherItMayListenTogether(t *testing.T) {
	tests.LogIn(tests.Plus(tests.New(t, tests.WithLiveEvents))).GetJSON("/api/data").AssertJSONPath("uses_listen_together", true)
	tests.LogIn(tests.New(t, tests.WithLiveEvents)).GetJSON("/api/data").AssertJSONPath("uses_listen_together", false)
	tests.LogIn(tests.Plus(tests.New(t))).GetJSON("/api/data").AssertJSONPath("uses_listen_together", false)
}

func TestAGuestWhoJoinsGetsTheQueueWhereTheHostIs(t *testing.T) {
	listeners := listenTogether(t)
	listeners.path = "/api/listening-sessions/" + listeners.start(listeners.host, 12.5, listeners.songs...).Token
	listeners.forgetEvents()
	listeners.Travel(3 * time.Second)

	session := listeners.join(listeners.guest)

	if *session.CurrentSongID != listeners.songs[0].ID || session.AnchorPosition != 12.5 || !session.IsPlaying ||
		session.ServerTime-session.AnchoredAt != 3000 {
		t.Fatalf("the guest starts elsewhere: %+v", session)
	}

	if !slices.Equal(queuedIDs(session), songIDs(listeners.songs...)) {
		t.Fatalf("the guest gets another queue: %v", queuedIDs(session))
	}

	if len(session.Members) != 2 || session.Members[0].IsHost == session.Members[1].IsHost {
		t.Fatalf("the members are %+v", session.Members)
	}
	listeners.assertHeard("listening_session.updated", listeners.host, listeners.guest)
}

func TestJoiningAgainChangesNothing(t *testing.T) {
	listeners := listenTogether(t)
	first := listeners.join(listeners.guest)

	if again := listeners.join(listeners.guest); again.Version != first.Version || len(again.Members) != 2 {
		t.Fatalf("joining again made the session %+v", again)
	}
}

func TestAGuestJoinsWithTheCodeTypedInLowercaseAndSpaced(t *testing.T) {
	listeners := listenTogether(t)
	started := listeners.start(listeners.host, 0, listeners.songs...)
	typed := strings.ToLower(started.Code[:3] + " " + started.Code[3:])

	session := listeners.ActingAs(&listeners.guest).
		PostJSON("/api/listening-sessions/join", map[string]any{"code": typed}).
		AssertOK().
		JSON[listeningSession]()

	if session.Token != started.Token || len(session.Members) != 2 {
		t.Fatalf("the guest joined %+v", session)
	}
}

func TestAnUnknownCodeJoinsNothing(t *testing.T) {
	listeners := listenTogether(t)

	listeners.ActingAs(&listeners.guest).
		PostJSON("/api/listening-sessions/join", map[string]any{"code": "AAAAAA"}).
		AssertNotFound()
}

func TestOnlyMembersReachASession(t *testing.T) {
	listeners := listenTogether(t)
	stranger := listeners.Create(factories.User)

	listeners.ActingAs(&stranger).PostJSON(listeners.path+"/members", nil).AssertNotFound()

	for _, user := range []models.User{stranger, listeners.guest} {
		acting := listeners.ActingAs(&user)
		acting.GetJSON(listeners.path).AssertNotFound()
		acting.PutJSON(listeners.path+"/songs", map[string]any{"songs": []string{}}).AssertNotFound()
	}
}

func TestSongsAMemberPlaysOnlyThroughTheSessionAreMarked(t *testing.T) {
	listeners := listenTogether(t)
	public := listeners.Create(factories.Song.State(factories.OwnedBy(listeners.host), factories.PublicSong))
	listeners.path = "/api/listening-sessions/" + listeners.start(listeners.host, 0, listeners.songs[0], public).Token

	marksFor := func(session listeningSession) []bool {
		marks := make([]bool, len(session.Songs))
		for i, song := range session.Songs {
			marks[i] = song.OnlyThroughSession
		}

		return marks
	}

	if marks := marksFor(listeners.join(listeners.guest)); !slices.Equal(marks, []bool{true, false}) {
		t.Fatalf("the guest's songs are marked %v", marks)
	}
	if marks := marksFor(listeners.read(listeners.host)); !slices.Equal(marks, []bool{false, false}) {
		t.Fatalf("the host's songs are marked %v", marks)
	}
}

func TestAMemberWhoLeavesNoLongerPlaysTheQueuedSongs(t *testing.T) {
	listeners := listenTogether(t)
	listeners.join(listeners.guest)
	acting := listeners.ActingAs(&listeners.guest)
	playURL := "/api/songs/" + listeners.songs[0].ID + "/play-url"
	acting.GetJSON(playURL).AssertOK()
	listeners.forgetEvents()

	acting.DeleteJSON(listeners.path+"/members", nil).AssertNoContent()

	acting.GetJSON(playURL).AssertForbidden()
	listeners.assertHeard("listening_session.ended", listeners.guest)
	listeners.assertHeard("listening_session.updated", listeners.host)
}

func TestGuestsGoOnAfterTheHostLeaves(t *testing.T) {
	listeners := listenTogether(t)
	listeners.join(listeners.guest)
	listeners.ActingAs(&listeners.host).DeleteJSON(listeners.path+"/members", nil).AssertNoContent()

	listeners.play(listeners.guest, listeners.songs[1], nil)
	if session := listeners.read(listeners.guest); *session.CurrentSongID != listeners.songs[1].ID || len(session.Members) != 1 {
		t.Fatalf("the session went on as %+v", session)
	}

	listeners.ActingAs(&listeners.guest).DeleteJSON(listeners.path+"/members", nil).AssertNoContent()
	listeners.AssertDatabaseEmpty("listening_sessions").AssertDatabaseEmpty("listening_session_songs")
}

func TestTheHostEndsTheSessionForEveryoneEvenWhenIdle(t *testing.T) {
	listeners := listenTogether(t)
	listeners.join(listeners.guest)
	listeners.forgetEvents()
	listeners.Travel(31 * time.Minute)

	listeners.ActingAs(&listeners.host).DeleteJSON(listeners.path, nil).AssertNoContent()

	listeners.AssertDatabaseEmpty("listening_sessions")
	listeners.assertHeard("listening_session.ended", listeners.host, listeners.guest)
	listeners.assertHeardOfEndByHost(true)
}

func TestOnlyTheHostEndsTheSessionForEveryone(t *testing.T) {
	listeners := listenTogether(t)
	listeners.ActingAs(&listeners.guest).DeleteJSON(listeners.path, nil).AssertNotFound()
	listeners.join(listeners.guest)

	listeners.ActingAs(&listeners.guest).DeleteJSON(listeners.path, nil).AssertForbidden()

	listeners.AssertDatabaseCount("listening_sessions", 1)
}

func TestStartingASessionLeavesTheOneBefore(t *testing.T) {
	listeners := listenTogether(t)
	listeners.join(listeners.guest)
	listeners.forgetEvents()

	listeners.start(listeners.guest, 0, listeners.songs[0])

	if session := listeners.read(listeners.host); len(session.Members) != 1 {
		t.Fatalf("the guest is still among %+v", session.Members)
	}
	listeners.assertHeard("listening_session.ended", listeners.guest)
}

func TestASessionLeavesOutSongsTheHostCannotOpen(t *testing.T) {
	listeners := listenTogether(t)
	foreign := listeners.Create(factories.Song)

	session := listeners.start(listeners.host, 80, foreign, listeners.songs[0], listeners.songs[0])

	if *session.CurrentSongID != listeners.songs[0].ID || session.AnchorPosition != 0 || len(session.Songs) != 1 {
		t.Fatalf("the session started as %+v", session)
	}
}

func TestASessionWithNothingToPlayIsStopped(t *testing.T) {
	listeners := listenTogether(t)

	if session := listeners.start(listeners.host, 80, listeners.Create(factories.Song)); session.CurrentSongID != nil || session.IsPlaying {
		t.Fatalf("the session started as %+v", session)
	}
}

func TestEveryMemberControlsPlaybackForEveryone(t *testing.T) {
	listeners := listenTogether(t)
	listeners.join(listeners.guest)
	listeners.forgetEvents()

	listeners.play(listeners.guest, listeners.songs[1], map[string]any{"position": 40, "from_song": listeners.songs[0].ID})
	if session := listeners.read(listeners.host); *session.CurrentSongID != listeners.songs[1].ID || session.AnchorPosition != 0 {
		t.Fatalf("another song starts from its beginning, not as %+v", session)
	}
	listeners.assertHeard("listening_session.updated", listeners.host, listeners.guest)

	listeners.play(listeners.guest, listeners.songs[1], map[string]any{"position": 75, "is_playing": false})
	if session := listeners.read(listeners.host); session.AnchorPosition != 75 || session.IsPlaying {
		t.Fatalf("the seek and the pause left %+v", session)
	}
}

func TestASongOutsideTheQueueCannotBePlayed(t *testing.T) {
	listeners := listenTogether(t)
	song := listeners.Create(factories.Song.State(factories.OwnedBy(listeners.host)))

	listeners.ActingAs(&listeners.host).
		PutJSON(listeners.path+"/playback", map[string]any{"song": song.ID, "position": 0, "is_playing": true}).
		AssertUnprocessable()
}

func TestASkipFromASongTheSessionHasLeftIsDropped(t *testing.T) {
	listeners := listenTogether(t)
	fromFirst := map[string]any{"from_song": listeners.songs[0].ID}

	skipped := listeners.play(listeners.host, listeners.songs[1], fromFirst)
	late := listeners.play(listeners.host, listeners.songs[2], fromFirst)

	listeners.assertPlays(listeners.songs[1])
	if late != skipped {
		t.Fatalf("the dropped skip moved the version from %d to %d", skipped, late)
	}
}

func TestTheSessionMovesOnOnlyOnceTheSongHadTimeToEnd(t *testing.T) {
	for name, scenario := range map[string]struct {
		elapsed      time.Duration
		playedLength any
		movesOn      bool
	}{
		"too early":                     {60 * time.Second, nil, false},
		"a little early":                {198 * time.Second, nil, true},
		"audio shorter than its length": {120 * time.Second, 121, true},
		"audio longer than its length":  {198 * time.Second, 300, true},
	} {
		t.Run(name, func(t *testing.T) {
			listeners := listenTogether(t)
			listeners.Travel(scenario.elapsed)

			listeners.endSong(listeners.host, listeners.songs[0], scenario.playedLength)

			current := listeners.songs[0]
			if scenario.movesOn {
				current = listeners.songs[1]
			}
			listeners.assertPlays(current)
		})
	}
}

func TestTwoReportsOfASongEndingMoveTheSessionOnOnce(t *testing.T) {
	listeners := listenTogether(t)
	listeners.join(listeners.guest)
	listeners.Travel(songLength * time.Second)

	first := listeners.endSong(listeners.host, listeners.songs[0], nil)
	second := listeners.endSong(listeners.guest, listeners.songs[0], nil)

	listeners.assertPlays(listeners.songs[1])
	if first != second {
		t.Fatalf("the members were told of versions %d and %d", first, second)
	}
}

func TestASongDeletedFromTheLibraryIsSkipped(t *testing.T) {
	listeners := listenTogether(t)
	if err := model.Delete(listeners.Context(), &listeners.songs[1]); err != nil {
		t.Fatal(err)
	}
	listeners.Travel(songLength * time.Second)

	listeners.endSong(listeners.host, listeners.songs[0], nil)

	listeners.assertPlays(listeners.songs[2])
}

func TestTheSessionStopsAfterItsLastSong(t *testing.T) {
	listeners := listenTogether(t)
	listeners.play(listeners.host, listeners.songs[2], nil)
	listeners.Travel(songLength * time.Second)

	listeners.endSong(listeners.host, listeners.songs[2], nil)

	if session := listeners.read(listeners.host); *session.CurrentSongID != listeners.songs[2].ID || session.IsPlaying {
		t.Fatalf("the session ended up as %+v", session)
	}
}

func TestMembersReorderTheQueueAndAddOnlySongsTheyCanOpen(t *testing.T) {
	listeners := listenTogether(t)
	joined := listeners.join(listeners.guest).Version
	own := listeners.Create(factories.Song.State(factories.OwnedBy(listeners.guest)))
	hosts := listeners.Create(factories.Song.State(factories.OwnedBy(listeners.host)))
	listeners.forgetEvents()

	version := listeners.change(listeners.guest, http.MethodPut, "/songs", map[string]any{
		"songs": songIDs(own, hosts, listeners.songs[1], own, listeners.songs[0]),
	})

	session := listeners.read(listeners.host)
	if expected := songIDs(own, listeners.songs[1], listeners.songs[0]); !slices.Equal(queuedIDs(session), expected) {
		t.Fatalf("the queue is %v instead of %v", queuedIDs(session), expected)
	}
	if version <= joined || session.Version != version {
		t.Fatalf("the version went from %d to %d, and reads as %d", joined, version, session.Version)
	}
	listeners.assertHeard("listening_session.updated", listeners.host, listeners.guest)
}

func TestReadingAPlayingSessionKeepsItFromGoingIdle(t *testing.T) {
	listeners := listenTogether(t)
	for range 3 {
		listeners.Travel(20 * time.Minute)
		listeners.read(listeners.host)
	}

	listeners.play(listeners.host, listeners.songs[0], map[string]any{"is_playing": false})
	listeners.Travel(20 * time.Minute)
	listeners.read(listeners.host)
	listeners.Travel(11 * time.Minute)

	listeners.ActingAs(&listeners.host).GetJSON(listeners.path).AssertNotFound()
	listeners.ActingAs(&listeners.guest).PostJSON(listeners.path+"/members", nil).AssertNotFound()
}

func TestIdleSessionsEndForEveryMember(t *testing.T) {
	listeners := listenTogether(t)
	listeners.join(listeners.guest)
	listeners.Travel(31 * time.Minute)
	busy := listeners.start(listeners.Create(factories.User), 0, listeners.Create(factories.Song))

	if err := listeningsessions.EndIdle(listeners.Context()); err != nil {
		t.Fatal(err)
	}

	listeners.AssertDatabaseCount("listening_sessions", 1).
		AssertDatabaseHas("listening_sessions", map[string]any{"token": busy.Token})
	listeners.assertHeard("listening_session.ended", listeners.host, listeners.guest)
	listeners.assertHeardOfEndByHost(false)
}

func TestDeletingAUserEndsTheirSessionAndTakesThemOutOfOthers(t *testing.T) {
	listeners := listenTogether(t)
	listeners.join(listeners.guest)
	elsewhere := listeners.start(listeners.host, 0, listeners.songs...)
	listeners.ActingAs(&listeners.guest).PostJSON("/api/listening-sessions/"+elsewhere.Token+"/members", nil).AssertOK()
	hosted := listeners.Create(factories.ListeningSession.For(&listeners.guest, "host"))
	if err := model.AttachTo(listeners.Context(), &hosted, "members", listeners.Create(factories.User).ID); err != nil {
		t.Fatal(err)
	}
	listeners.Create(factories.UserWithRole(enums.RoleAdmin).State(factories.InOrganizationOf(listeners.host)))
	listeners.forgetEvents()

	if err := users.Delete(listeners.Context(), listeners.guest); err != nil {
		t.Fatal(err)
	}

	listeners.AssertModelMissing(&hosted).AssertDatabaseCount("listening_sessions", 1)
	if heard := listeners.heard("listening_session.ended"); len(heard) != 2 {
		t.Fatalf("users %v heard of the end", heard)
	}
	listeners.assertHeardOfEndByHost(false)
	listeners.assertHeard("listening_session.updated", listeners.host)
}

func TestReadingASessionTakesNoQueryPerSong(t *testing.T) {
	var count atomic.Int64
	listeners := listenTogether(t, tests.CountQueries(&count))
	queriesWith := func(added int) int64 {
		songs := listeners.CreateMany(added, factories.Song.State(factories.OwnedBy(listeners.host)))
		listeners.path = "/api/listening-sessions/" + listeners.start(listeners.host, 0, songs...).Token
		listeners.join(listeners.guest)
		count.Store(0)
		listeners.read(listeners.guest)

		return count.Load()
	}

	if few, many := queriesWith(5), queriesWith(15); many >= few+10 {
		t.Fatalf("5 songs took %d queries, and 15 took %d", few, many)
	}
}

// committedListeners are users of one organization in a context whose changes other connections see.
func committedListeners(t *testing.T, count int) (context.Context, []models.User) {
	t.Helper()

	ctx := context.WithoutCancel(tests.Committing(t, tests.New(t)))
	users, err := factories.User.CreateMany(ctx, count)
	if err != nil {
		t.Fatal(err)
	}
	for i := range users {
		users[i].OrganizationID = users[0].OrganizationID
	}
	listeners := model.Query[models.User]().WhereIn("id", userIDs(users))
	if _, err := listeners.Update(ctx, db.Values{"organization_id": users[0].OrganizationID}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := listeners.Delete(ctx); err != nil {
			t.Error(err)
		}
	})

	return ctx, users
}

func startSession(ctx context.Context, host models.User) (string, error) {
	return listeningsessions.Start(ctx, repositories.Viewer{User: host}, nil, listeningsessions.Playback{})
}

func TestGuestsJoinAtOnceWhileTheHostLeaves(t *testing.T) {
	ctx, users := committedListeners(t, 6)
	host, stayer, guests := users[0], users[1], users[2:]

	for range 10 {
		token, err := startSession(ctx, host)
		if err != nil {
			t.Fatal(err)
		}
		if err := listeningsessions.Join(ctx, token, stayer); err != nil {
			t.Fatal(err)
		}

		var group sync.WaitGroup
		for _, guest := range guests {
			group.Go(func() {
				if err := listeningsessions.Join(db.Concurrent(ctx), token, guest); err != nil {
					t.Error(err)
				}
			})
		}
		group.Go(func() {
			if _, err := startSession(db.Concurrent(ctx), host); err != nil {
				t.Error(err)
			}
		})
		group.Wait()

		session, err := repositories.FindListeningSession(ctx, token)
		if err != nil || session == nil || len(session.Members) != len(guests)+1 {
			t.Fatalf("the session is %+v, %v", session, err)
		}
	}
}

func TestAGuestWhoJoinsAsTheLastMemberLeavesKeepsTheSession(t *testing.T) {
	ctx, users := committedListeners(t, 2)
	host, guest := users[0], users[1]

	for range 20 {
		token, err := startSession(ctx, host)
		if err != nil {
			t.Fatal(err)
		}

		var group sync.WaitGroup
		var joinErr, leaveErr error
		group.Go(func() { joinErr = listeningsessions.Join(db.Concurrent(ctx), token, guest) })
		group.Go(func() { _, leaveErr = startSession(db.Concurrent(ctx), host) })
		group.Wait()

		if leaveErr != nil {
			t.Fatal(leaveErr)
		}
		if _, err := listeningsessions.FindForMember(ctx, token, guest); !errors.Is(err, joinErr) {
			t.Fatalf("joining gave %v, and reading the session %v", joinErr, err)
		}
	}
}

func TestAUserWhoJoinsTwoSessionsAtOnceIsInOne(t *testing.T) {
	ctx, users := committedListeners(t, 3)
	guest := users[2]

	for range 10 {
		var group sync.WaitGroup
		for _, host := range users[:2] {
			token, err := startSession(ctx, host)
			if err != nil {
				t.Fatal(err)
			}
			group.Go(func() {
				if err := listeningsessions.Join(db.Concurrent(ctx), token, guest); err != nil {
					t.Error(err)
				}
			})
		}
		group.Wait()

		ids, err := repositories.GetIDsOfListeningSessionsOfUser(ctx, guest, "")
		if err != nil || len(ids) != 1 {
			t.Fatalf("the guest is in the sessions %v, %v", ids, err)
		}
	}
}

func userIDs(users []models.User) []int64 {
	ids := make([]int64, len(users))
	for i, user := range users {
		ids[i] = user.ID
	}

	return ids
}
