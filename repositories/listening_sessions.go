package repositories

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// FindListeningSession loads the session with its members. It is nil when there is none.
func FindListeningSession(ctx context.Context, token string) (*models.ListeningSession, error) {
	return optional(model.Query[models.ListeningSession]().With("members").WhereEq("token", token).First(ctx))
}

// FindListeningSessionToken is nil when no session has the code.
func FindListeningSessionToken(ctx context.Context, code string) (*string, error) {
	return optional(model.Query[models.ListeningSession]().WhereEq("code", code).Value[string](ctx, "token"))
}

// LockListeningSession keeps other changes of the session waiting until the transaction ends.
func LockListeningSession(ctx context.Context, token string) (*models.ListeningSession, error) {
	return optional(model.Query[models.ListeningSession]().
		With("members").
		WhereEq("token", token).
		LockForUpdate().
		First(ctx))
}

// GetIDsOfListeningSessionsOfUser is the sessions the user hosts or is a member of, and the one with the token.
func GetIDsOfListeningSessionsOfUser(ctx context.Context, user models.User, token string) ([]int64, error) {
	return model.Query[models.ListeningSession]().
		WhereEq("token", token).
		OrWhereEq("host_id", user.ID).
		OrHasWhere("members", func(members *model.Builder[models.User]) *model.Builder[models.User] {
			return members.WhereEq("users.id", user.ID)
		}).
		Pluck[int64](ctx, "id")
}

// GetListeningSessionsOfUsers loads the sessions any of the users is a member of, with their members.
func GetListeningSessionsOfUsers(ctx context.Context, userIDs []int64) ([]models.ListeningSession, error) {
	return model.Query[models.ListeningSession]().
		With("members").
		HasWhere("members", func(members *model.Builder[models.User]) *model.Builder[models.User] {
			return members.WhereIn("users.id", userIDs)
		}).
		Get(ctx)
}

// LockListeningSessions locks the sessions in an order that keeps two transactions from waiting for each other.
func LockListeningSessions(ctx context.Context, ids []int64) ([]models.ListeningSession, error) {
	return model.Query[models.ListeningSession]().
		With("members", "host").
		WhereIn("id", ids).
		OrderBy("id").
		LockForUpdate().
		Get(ctx)
}

func GetTokensOfIdleListeningSessions(ctx context.Context, now time.Time) ([]string, error) {
	return model.Query[models.ListeningSession]().
		WhereLe("active_at", now.Add(-models.ListeningSessionIdleTime)).
		Pluck[string](ctx, "token")
}

// GetSongIDsInListeningSession is the session's queue, in order.
func GetSongIDsInListeningSession(ctx context.Context, session models.ListeningSession) ([]string, error) {
	return model.Query[models.ListeningSessionSong]().
		WhereEq("listening_session_id", session.ID).
		OrderBy("position").
		Pluck[string](ctx, "song_id")
}

// GetSongsInListeningSession is the session's queue with the details the viewer sees, whether or not they may open
// the songs outside it.
func GetSongsInListeningSession(ctx context.Context, viewer Viewer, session models.ListeningSession) ([]models.Song, error) {
	ids, err := GetSongIDsInListeningSession(ctx, session)
	if err != nil {
		return nil, err
	}

	songs := model.Query[models.Song]().Scope(withSongDetails(viewer))

	return getInOrder(ctx, songs, ids, func(song models.Song) string { return song.ID })
}

// FilterExistingSongIDs keeps the IDs that still name a song or an episode, in order.
func FilterExistingSongIDs(ctx context.Context, ids []string) ([]string, error) {
	return filterIDs(ctx, model.Query[models.Song](), ids)
}

// FilterSongIDsOpenToUser keeps the IDs of the songs and episodes the user may open, in order and each once. Public
// songs count even when the user leaves them out of their lists.
func FilterSongIDsOpenToUser(ctx context.Context, viewer Viewer, ids []string) ([]string, error) {
	viewer.IncludesPublicMedia = true

	return filterIDs(ctx, model.Query[models.Song]().Scope(AccessibleSongs(viewer)), ids)
}
