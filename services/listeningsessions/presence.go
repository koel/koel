package listeningsessions

import (
	"context"
	"slices"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"

	"app/models"
	"app/repositories"
	"app/services"
)

const (
	PresenceTick = "track-listening-session-presence"

	presenceEvery = 2 * time.Second
	awayAfter     = 8 * time.Second
)

// TrackPresence has each web server keep the members connected to it from showing as away, and tell the sessions on it
// of members who came back or went away, wherever they were connected.
func TrackPresence() laravel.Tick {
	return laravel.Tick{
		Name:  PresenceTick,
		Every: presenceEvery,
		When:  laravel.Host.IsServer,
		Run:   trackPresence,
	}
}

// FindConnectedMembers is the session's members with a browser connected to any server.
func FindConnectedMembers(ctx context.Context, session models.ListeningSession) (map[int64]bool, error) {
	return findConnected(ctx, memberIDs([]models.ListeningSession{session}))
}

func trackPresence(ctx context.Context) error {
	connectedHere := services.From(ctx).EventStreams.ConnectedUserIDs()
	if len(connectedHere) == 0 {
		return nil
	}

	sessions, err := repositories.GetListeningSessionsOfUsers(ctx, connectedHere)
	if err != nil || len(sessions) == 0 {
		return err
	}

	members := memberIDs(sessions)
	presence := map[string]any{}
	for _, userID := range connectedHere {
		if slices.Contains(members, userID) {
			presence[presenceKey(userID)] = true
		}
	}
	if err := cache.PutMany(ctx, presence, awayAfter); err != nil {
		return err
	}

	changed, err := noteChangedPresence(ctx, members)
	if err != nil {
		return err
	}

	for _, session := range sessions {
		if slices.ContainsFunc(session.Members, func(member models.User) bool { return changed[member.ID] }) {
			if err := announceUpdate(ctx, session); err != nil {
				return err
			}
		}
	}

	return nil
}

// markConnected keeps a member who just reached the session from showing as away until the next tick.
func markConnected(ctx context.Context, user models.User) error {
	return cache.Put(ctx, presenceKey(user.ID), true, awayAfter)
}

// markArrivalAnnounced keeps the next tick from announcing a member whose arrival the session just announced.
func markArrivalAnnounced(ctx context.Context, user models.User) error {
	if err := markConnected(ctx, user); err != nil {
		return err
	}

	_, err := cache.Add(ctx, shownConnectedKey(user.ID), true, models.ListeningSessionIdleTime)

	return err
}

// noteChangedPresence returns the users whose presence differs from what was last announced. Of several servers that
// notice the same change, one announces it.
func noteChangedPresence(ctx context.Context, userIDs []int64) (map[int64]bool, error) {
	connected, err := findConnected(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	shownKeys := make([]string, len(userIDs))
	for i, userID := range userIDs {
		shownKeys[i] = shownConnectedKey(userID)
	}
	shown, err := cache.Many[bool](ctx, shownKeys...)
	if err != nil {
		return nil, err
	}

	changed := map[int64]bool{}
	for _, userID := range userIDs {
		key := shownConnectedKey(userID)

		var hasChanged bool
		switch {
		case connected[userID] && !shown[key]:
			hasChanged, err = cache.Add(ctx, key, true, models.ListeningSessionIdleTime)
		case !connected[userID] && shown[key]:
			_, hasChanged, err = cache.Pull[bool](ctx, key)
		}
		if err != nil {
			return nil, err
		}

		changed[userID] = hasChanged
	}

	return changed, nil
}

func findConnected(ctx context.Context, userIDs []int64) (map[int64]bool, error) {
	keys := make([]string, len(userIDs))
	for i, userID := range userIDs {
		keys[i] = presenceKey(userID)
	}

	present, err := cache.Many[bool](ctx, keys...)
	if err != nil {
		return nil, err
	}

	connected := make(map[int64]bool, len(userIDs))
	for _, userID := range userIDs {
		connected[userID] = present[presenceKey(userID)]
	}

	return connected, nil
}

func memberIDs(sessions []models.ListeningSession) []int64 {
	var userIDs []int64
	for _, session := range sessions {
		for _, member := range session.Members {
			userIDs = append(userIDs, member.ID)
		}
	}

	return userIDs
}

func presenceKey(userID int64) string {
	return "listening-session-presence:" + strconv.FormatInt(userID, 10)
}

func shownConnectedKey(userID int64) string {
	return "listening-session-shown-connected:" + strconv.FormatInt(userID, 10)
}
