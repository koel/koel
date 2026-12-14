package listeningsessions

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/repositories"
)

// songEndTolerance is how many seconds early, by the session's clock, a member's player may finish a song: the
// members' clocks never agree exactly.
const songEndTolerance = 5.0

// Playback is what a member made the player do.
type Playback struct {
	SongID    string
	Position  float64
	IsPlaying bool
	// FromSongID is the song the member was on.
	FromSongID *string
}

// SongEnd is a member's player reaching the end of a song. PlayedLength is how long the player found it to be.
type SongEnd struct {
	SongID       string
	PlayedLength *float64
}

// UpdatePlayback starts another song from its beginning. It ignores a skip from a song the session has already left,
// as when two members skip at once.
func UpdatePlayback(ctx context.Context, token string, member models.User, playback Playback) (int64, error) {
	return change(ctx, token, member, func(ctx context.Context, session *models.ListeningSession) error {
		songIDs, err := repositories.GetSongIDsInListeningSession(ctx, *session)
		if err != nil {
			return err
		}

		if !slices.Contains(songIDs, playback.SongID) {
			return ErrSongNotQueued
		}

		if !session.IsCurrentSong(playback.SongID) {
			if playback.FromSongID != nil && !session.IsCurrentSong(*playback.FromSongID) {
				return nil
			}
			playback.Position = 0
		}

		return save(ctx, session, db.Values{
			"current_song_id": playback.SongID,
			"anchor_position": playback.Position,
			"anchored_at_ms":  date.Now(ctx).UnixMilli(),
			"is_playing":      playback.IsPlaying,
		})
	})
}

// EndSong moves the session on to its next song, or stops it after the last one. It ignores a report about a song the
// session has left, and one that comes before the song had time to end.
func EndSong(ctx context.Context, token string, member models.User, songEnd SongEnd) (int64, error) {
	return change(ctx, token, member, func(ctx context.Context, session *models.ListeningSession) error {
		if !session.IsCurrentSong(songEnd.SongID) {
			return nil
		}

		isEarly, err := endsTooEarly(ctx, *session, songEnd)
		if isEarly || err != nil {
			return err
		}

		next, err := findNextSongID(ctx, *session, songEnd.SongID)
		if err != nil {
			return err
		}

		changes := db.Values{"anchor_position": 0.0, "anchored_at_ms": date.Now(ctx).UnixMilli()}
		if next == "" {
			changes["is_playing"] = false
		} else {
			changes["current_song_id"] = next
		}

		return save(ctx, session, changes)
	})
}

// endsTooEarly goes by the shorter length, as the audio may be shorter than the library says.
func endsTooEarly(ctx context.Context, session models.ListeningSession, songEnd SongEnd) (bool, error) {
	songs, err := repositories.GetSongsByIDs(ctx, []string{songEnd.SongID})
	if len(songs) == 0 || err != nil {
		return false, err
	}

	length := songs[0].Length
	if songEnd.PlayedLength != nil {
		length = min(length, *songEnd.PlayedLength)
	}

	return session.PositionAt(date.Now(ctx)) < length-songEndTolerance, nil
}

// findNextSongID skips the songs that were deleted since they were queued. It is empty at the end of the queue.
func findNextSongID(ctx context.Context, session models.ListeningSession, songID string) (string, error) {
	queued, err := repositories.GetSongIDsInListeningSession(ctx, session)
	if err != nil {
		return "", err
	}

	i := slices.Index(queued, songID)
	if i < 0 {
		return "", nil
	}

	following, err := repositories.FilterExistingSongIDs(ctx, queued[i+1:])
	if len(following) == 0 || err != nil {
		return "", err
	}

	return following[0], nil
}

// ReplaceSongs keeps the queued songs open to everyone in the session, and adds only songs the member can open
// themselves.
func ReplaceSongs(ctx context.Context, token string, member repositories.Viewer, songIDs []string) (int64, error) {
	return change(ctx, token, member.User, func(ctx context.Context, session *models.ListeningSession) error {
		queued, err := repositories.GetSongIDsInListeningSession(ctx, *session)
		if err != nil {
			return err
		}

		accessible, err := repositories.FilterSongIDsOpenToUser(ctx, member, songIDs)
		if err != nil {
			return err
		}

		if _, err := model.Query[models.ListeningSessionSong]().WhereEq("listening_session_id", session.ID).Delete(ctx); err != nil {
			return err
		}

		if err := saveSongs(ctx, *session, keepAllowed(songIDs, queued, accessible)); err != nil {
			return err
		}

		return save(ctx, session, db.Values{})
	})
}

func keepAllowed(songIDs []string, allowed ...[]string) []string {
	remaining := map[string]bool{}
	for _, id := range slices.Concat(allowed...) {
		remaining[id] = true
	}

	kept := make([]string, 0, len(songIDs))
	for _, id := range songIDs {
		if remaining[id] {
			kept = append(kept, id)
			delete(remaining, id)
		}
	}

	return kept
}

func saveSongs(ctx context.Context, session models.ListeningSession, songIDs []string) error {
	songs := make([]models.ListeningSessionSong, len(songIDs))
	for i, id := range songIDs {
		songs[i] = models.ListeningSessionSong{ListeningSessionID: session.ID, SongID: id, Position: int64(i)}
	}

	return model.InsertMany(ctx, songs)
}
