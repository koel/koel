// Package listeningsessions is Listen Together: members play the same queue at the same moment. Every change is stored
// first, then announced to the members' browsers, which read the session back.
package listeningsessions

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services/broadcasting"
)

const (
	updatedEvent = "listening_session.updated"
	endedEvent   = "listening_session.ended"

	// attempts is for members who change the same sessions at once.
	attempts = 3
)

var (
	// ErrNotFound doesn't tell whether someone else's session exists.
	ErrNotFound error = &web.Error{
		Status:  http.StatusNotFound,
		Message: "The Listen Together session has ended or doesn't exist.",
	}
	ErrSongNotQueued error = &web.Error{
		Status:  http.StatusUnprocessableEntity,
		Message: "The song isn't in the Listen Together queue.",
	}
)

type announcement struct {
	Token string `json:"token"`
	// ByHost marks an end the host chose for everyone.
	ByHost bool `json:"by_host,omitzero"`
}

// Start has the host leave the sessions they are in. Songs they can't open are left out of the queue, and when that
// takes the current song away, the session starts with its first one.
func Start(ctx context.Context, host repositories.Viewer, songIDs []string, playback Playback) (string, error) {
	accessible, err := repositories.FilterSongIDsOpenToUser(ctx, host, songIDs)
	if err != nil {
		return "", err
	}

	var token string
	err = changeSessionsOf(ctx, host.User, "", func(ctx context.Context, sessions []models.ListeningSession) error {
		if _, err := leaveOtherSessions(ctx, sessions, host.User, ""); err != nil {
			return err
		}

		session := newSession(ctx, host.User, accessible, playback)
		if err := model.Create(ctx, &session); err != nil {
			return err
		}
		token = session.Token

		if err := model.AttachTo(ctx, &session, "members", host.ID); err != nil {
			return err
		}

		return saveSongs(ctx, session, accessible)
	})
	if err != nil {
		return "", err
	}

	return token, markArrivalAnnounced(ctx, host.User)
}

func newSession(ctx context.Context, host models.User, songIDs []string, playback Playback) models.ListeningSession {
	now := date.Now(ctx)
	session := models.ListeningSession{HostID: host.ID, AnchoredAtMs: now.UnixMilli(), ActiveAt: now}

	switch {
	case slices.Contains(songIDs, playback.SongID):
		session.CurrentSongID = &playback.SongID
		session.AnchorPosition = playback.Position
		session.IsPlaying = playback.IsPlaying
	case len(songIDs) > 0:
		session.CurrentSongID = &songIDs[0]
		session.IsPlaying = playback.IsPlaying
	}

	return session
}

// FindForMember is ErrNotFound for anyone but a member, and once the session is idle.
func FindForMember(ctx context.Context, token string, user models.User) (models.ListeningSession, error) {
	session, err := repositories.FindListeningSession(ctx, token)
	if err != nil {
		return models.ListeningSession{}, err
	}

	return checkMember(ctx, session, user)
}

func checkMember(ctx context.Context, session *models.ListeningSession, user models.User) (models.ListeningSession, error) {
	if session != nil && session.IsIdle(date.Now(ctx)) {
		return models.ListeningSession{}, ErrNotFound
	}

	return checkMemberEvenIdle(session, user)
}

// FindForMemberEvenIdle is ErrNotFound for anyone but a member.
func FindForMemberEvenIdle(ctx context.Context, token string, user models.User) (models.ListeningSession, error) {
	session, err := repositories.FindListeningSession(ctx, token)
	if err != nil {
		return models.ListeningSession{}, err
	}

	return checkMemberEvenIdle(session, user)
}

func checkMemberEvenIdle(session *models.ListeningSession, user models.User) (models.ListeningSession, error) {
	if session == nil || !session.HasMember(user) {
		return models.ListeningSession{}, ErrNotFound
	}

	return *session, nil
}

// Join takes the user out of the other sessions they are in. Only the host's organization may join.
func Join(ctx context.Context, token string, user models.User) error {
	hasJoined := false
	err := changeSessionsOf(ctx, user, token, func(ctx context.Context, sessions []models.ListeningSession) error {
		session, err := leaveOtherSessions(ctx, sessions, user, token)
		if err != nil {
			return err
		}

		if session == nil || session.IsIdle(date.Now(ctx)) || session.Host.OrganizationID != user.OrganizationID {
			return ErrNotFound
		}

		if session.HasMember(user) {
			return nil
		}

		if err := model.AttachTo(ctx, session, "members", user.ID); err != nil {
			return err
		}
		session.Members = append(session.Members, user)
		hasJoined = true

		return save(ctx, session, db.Values{})
	})
	if err != nil {
		return err
	}

	if hasJoined {
		return markArrivalAnnounced(ctx, user)
	}

	return markConnected(ctx, user)
}

// JoinWithCode is Join for a code people type, so it ignores case and spaces. It returns the session's token.
func JoinWithCode(ctx context.Context, code string, user models.User) (string, error) {
	token, err := repositories.FindListeningSessionToken(ctx, strings.ToUpper(strings.Join(strings.Fields(code), "")))
	if err != nil {
		return "", err
	}

	if token == nil {
		return "", ErrNotFound
	}

	return *token, Join(ctx, *token, user)
}

// Leave ends the session when its last member leaves. The member's other browsers leave with this one.
func Leave(ctx context.Context, token string, user models.User) error {
	_, err := change(ctx, token, user, func(ctx context.Context, session *models.ListeningSession) error {
		return removeMember(ctx, session, user)
	})

	return err
}

// RemoveUser ends the sessions the user hosts for everyone, and takes the user out of the others.
func RemoveUser(ctx context.Context, user models.User) error {
	return changeSessionsOf(ctx, user, "", func(ctx context.Context, sessions []models.ListeningSession) error {
		for _, session := range sessions {
			var err error
			if session.HostID == user.ID {
				err = end(ctx, session, announcement{Token: session.Token})
			} else {
				err = removeMember(ctx, &session, user)
			}
			if err != nil {
				return err
			}
		}

		return nil
	})
}

// End ends the session for every member, even when it is idle.
func End(ctx context.Context, token string, member models.User) error {
	return db.TransactionWithAttempts(ctx, attempts, func(ctx context.Context) error {
		found, err := repositories.LockListeningSession(ctx, token)
		if err != nil {
			return err
		}

		session, err := checkMemberEvenIdle(found, member)
		if err != nil {
			return err
		}

		return end(ctx, session, announcement{Token: session.Token, ByHost: true})
	})
}

// EndIdle ends the sessions nobody has played anything in for half an hour.
func EndIdle(ctx context.Context) error {
	tokens, err := repositories.GetTokensOfIdleListeningSessions(ctx, date.Now(ctx))
	if err != nil {
		return err
	}

	for _, token := range tokens {
		err := db.TransactionWithAttempts(ctx, attempts, func(ctx context.Context) error {
			session, err := repositories.LockListeningSession(ctx, token)
			if session == nil || err != nil || !session.IsIdle(date.Now(ctx)) {
				return err
			}

			return end(ctx, *session, announcement{Token: session.Token})
		})
		if err != nil {
			return err
		}
	}

	return nil
}

// KeepAlive has a member who reads the session while it plays keep it from going idle.
func KeepAlive(ctx context.Context, session models.ListeningSession) error {
	if !session.IsPlaying {
		return nil
	}

	_, err := model.Query[models.ListeningSession]().
		WhereEq("id", session.ID).
		Update(ctx, db.Values{"active_at": date.Now(ctx)})

	return err
}

// leaveOtherSessions returns the session with the token, which the user stays in.
func leaveOtherSessions(ctx context.Context, sessions []models.ListeningSession, user models.User, token string) (*models.ListeningSession, error) {
	var kept *models.ListeningSession
	for _, session := range sessions {
		switch {
		case session.Token == token:
			kept = &session
		case session.HasMember(user):
			if err := removeMember(ctx, &session, user); err != nil {
				return nil, err
			}
		}
	}

	return kept, nil
}

var errSessionsChanged = errors.New("the user's Listen Together sessions changed")

// changeSessionsOf locks the user, so that a user who joins two sessions at once ends up in one, and then their sessions
// and the one with the token. MySQL and MariaDB show a transaction the rows as they were at its first read without a
// lock, so it looks for the sessions before the transaction, and starts again when the user got into another one since.
func changeSessionsOf(
	ctx context.Context,
	user models.User,
	token string,
	apply func(ctx context.Context, sessions []models.ListeningSession) error,
) error {
	var err error
	for range attempts {
		var ids []int64
		if ids, err = repositories.GetIDsOfListeningSessionsOfUser(ctx, user, token); err != nil {
			return err
		}

		err = db.TransactionWithAttempts(ctx, attempts, func(ctx context.Context) error {
			sessions, err := lockSessions(ctx, user, token, ids)
			if err != nil {
				return err
			}

			return apply(ctx, sessions)
		})
		if !errors.Is(err, errSessionsChanged) {
			return err
		}
	}

	return err
}

func lockSessions(ctx context.Context, user models.User, token string, ids []int64) ([]models.ListeningSession, error) {
	if err := repositories.LockUser(ctx, user.ID); err != nil {
		return nil, err
	}

	sessions, err := repositories.LockListeningSessions(ctx, ids)
	if err != nil {
		return nil, err
	}

	current, err := repositories.GetIDsOfListeningSessionsOfUser(ctx, user, token)
	if err != nil {
		return nil, err
	}

	if slices.ContainsFunc(current, func(id int64) bool { return !slices.Contains(ids, id) }) {
		return nil, errSessionsChanged
	}

	return sessions, nil
}

func removeMember(ctx context.Context, session *models.ListeningSession, user models.User) error {
	if _, err := model.DetachFrom(ctx, session, "members", user.ID); err != nil {
		return err
	}

	if err := broadcasting.SendToUser(ctx, user, endedEvent, announcement{Token: session.Token}); err != nil {
		return err
	}

	session.Members = slices.DeleteFunc(session.Members, func(member models.User) bool { return member.ID == user.ID })
	if len(session.Members) == 0 {
		return model.Delete(ctx, session)
	}

	return save(ctx, session, db.Values{})
}

func end(ctx context.Context, session models.ListeningSession, ending announcement) error {
	for _, member := range session.Members {
		if err := broadcasting.SendToUser(ctx, member, endedEvent, ending); err != nil {
			return err
		}
	}

	return model.Delete(ctx, &session)
}

// change has one member at a time change the session, and returns its version afterwards.
func change(
	ctx context.Context,
	token string,
	member models.User,
	apply func(ctx context.Context, session *models.ListeningSession) error,
) (int64, error) {
	var version int64
	err := db.TransactionWithAttempts(ctx, attempts, func(ctx context.Context) error {
		found, err := repositories.LockListeningSession(ctx, token)
		if err != nil {
			return err
		}

		session, err := checkMember(ctx, found, member)
		if err != nil {
			return err
		}

		if err := apply(ctx, &session); err != nil {
			return err
		}
		version = session.Version

		return nil
	})

	return version, err
}

// save needs the session locked. Every change counts as activity and moves the version on.
func save(ctx context.Context, session *models.ListeningSession, changes db.Values) error {
	changes["version"] = session.Version + 1
	changes["active_at"] = date.Now(ctx)

	if err := model.Update(ctx, session, changes); err != nil {
		return err
	}

	return announceUpdate(ctx, *session)
}

func announceUpdate(ctx context.Context, session models.ListeningSession) error {
	for _, member := range session.Members {
		if err := broadcasting.SendToUser(ctx, member, updatedEvent, announcement{Token: session.Token}); err != nil {
			return err
		}
	}

	return nil
}
