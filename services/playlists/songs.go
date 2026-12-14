package playlists

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/library"
)

// ReplaceSongs makes the songs the playlist's only ones. It shares them with the other members as AddSongs does.
func ReplaceSongs(ctx context.Context, playlist models.Playlist, replacer models.User, songIDs []string, isPlus bool) error {
	if playlist.IsSmart() {
		return ErrSmartPlaylist
	}

	err := changeSongs(ctx, playlist, func(ctx context.Context) error {
		if _, err := entriesOf(playlist).Delete(ctx); err != nil {
			return err
		}

		return appendSharedSongs(ctx, playlist, replacer, songIDs, isPlus)
	})
	if err != nil {
		return err
	}

	return announceContentChange(ctx, playlist, replacer)
}

// AddSongs adds the songs to the end of the playlist, leaving the ones it holds already where they are. In a
// collaborative playlist, the adder's songs become public, so the other members can play them.
func AddSongs(ctx context.Context, playlist models.Playlist, adder models.User, songIDs []string, isPlus bool) error {
	err := changeSongs(ctx, playlist, func(ctx context.Context) error {
		positions, err := repositories.GetPositionsInPlaylist(ctx, playlist, songIDs)
		if err != nil {
			return err
		}

		var newIDs []string
		for _, id := range songIDs {
			if _, exists := positions[id]; !exists {
				newIDs = append(newIDs, id)
			}
		}

		return appendSharedSongs(ctx, playlist, adder, newIDs, isPlus)
	})
	if err != nil {
		return err
	}

	return announceContentChange(ctx, playlist, adder)
}

func appendSharedSongs(ctx context.Context, playlist models.Playlist, adder models.User, songIDs []string, isPlus bool) error {
	if err := appendSongs(ctx, playlist, adder, songIDs); err != nil {
		return err
	}

	if !playlist.IsCollaborative(isPlus) {
		return nil
	}

	return library.PublicizePlaylistSongsOf(ctx, playlist, adder)
}

// changeSongs makes simultaneous changes wait for each other. The lock comes before any other read, since MariaDB
// shows the transaction the rows as they were at its first one.
func changeSongs(ctx context.Context, playlist models.Playlist, change func(ctx context.Context) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := repositories.LockPlaylist(ctx, playlist.ID); err != nil {
			return err
		}

		return change(ctx)
	})
}

// appendSongs adds a song named twice once, at its later place.
func appendSongs(ctx context.Context, playlist models.Playlist, adder models.User, songIDs []string) error {
	if len(songIDs) == 0 {
		return nil
	}

	last, err := repositories.GetLastPositionInPlaylist(ctx, playlist)
	if err != nil {
		return err
	}

	positions := make(map[string]int64, len(songIDs))
	for i, id := range songIDs {
		positions[id] = last + int64(i) + 1
	}

	entries := make([]models.PlaylistEntry, 0, len(positions))
	for id, position := range positions {
		entries = append(entries, models.PlaylistEntry{
			PlaylistID: playlist.ID,
			SongID:     id,
			UserID:     adder.ID,
			Position:   position,
		})
	}
	slices.SortFunc(entries, func(a, b models.PlaylistEntry) int { return int(a.Position - b.Position) })

	return model.InsertMany(ctx, entries)
}

func RemoveSongs(ctx context.Context, playlist models.Playlist, remover models.User, songIDs []string) error {
	err := changeSongs(ctx, playlist, func(ctx context.Context) error {
		for chunk := range slices.Chunk(songIDs, songsPerQuery) {
			if _, err := entriesOf(playlist).WhereIn("song_id", chunk).Delete(ctx); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	return announceContentChange(ctx, playlist, remover)
}

const songsPerQuery = 500

// MoveSongs puts the songs next to the target, in the order given. Songs the playlist doesn't hold are ignored.
func MoveSongs(
	ctx context.Context,
	playlist models.Playlist,
	mover models.User,
	songIDs []string,
	targetID string,
	placement enums.Placement,
) error {
	if playlist.IsSmart() {
		return ErrSmartPlaylist
	}

	err := changeSongs(ctx, playlist, func(ctx context.Context) error {
		positions, err := repositories.GetPositionsInPlaylist(ctx, playlist, append(slices.Clone(songIDs), targetID))
		if err != nil {
			return err
		}

		target, exists := positions[targetID]
		moving := distinctIn(positions, songIDs)
		if !exists || len(moving) == 0 {
			return nil
		}

		if placement == enums.PlaceAfter {
			target++
		}

		return moveTo(ctx, playlist, moving, positions, target)
	})
	if err != nil {
		return err
	}

	return announceContentChange(ctx, playlist, mover)
}

func distinctIn(positions map[string]int64, songIDs []string) []string {
	seen := make(map[string]bool, len(songIDs))
	var found []string
	for _, id := range songIDs {
		if _, exists := positions[id]; exists && !seen[id] {
			seen[id] = true
			found = append(found, id)
		}
	}

	return found
}

// moveTo writes the moving songs from the target position on, after the songs between their old places and the new
// one have shifted to close the gaps.
func moveTo(ctx context.Context, playlist models.Playlist, moving []string, positions map[string]int64, target int64) error {
	var before, after []int64
	for _, id := range moving {
		if positions[id] < target {
			before = append(before, positions[id])
		} else {
			after = append(after, positions[id])
		}
	}
	slices.Sort(before)
	slices.Sort(after)

	lowest, highest := target, target
	if len(before) > 0 {
		lowest = before[0]
	}
	if len(after) > 0 {
		highest = after[len(after)-1]
	}

	_, err := entriesOf(playlist).
		WhereBetween("position", lowest, highest).
		WhereNotIn("song_id", moving).
		Update(ctx, db.Values{"position": shiftedPosition(before, after, target)})
	if err != nil {
		return err
	}

	first := target - int64(len(before))
	for i, id := range moving {
		_, err := entriesOf(playlist).WhereEq("song_id", id).Update(ctx, db.Values{"position": first + int64(i)})
		if err != nil {
			return err
		}
	}

	return nil
}

// shiftedPosition moves each staying song by how many moving songs pass it.
func shiftedPosition(before, after []int64, target int64) any {
	var cases strings.Builder
	var bindings []any

	for i, lower := range before {
		upper := target
		if i+1 < len(before) {
			upper = before[i+1]
		}

		cases.WriteString(" WHEN position > ? AND position < ? THEN position - ?")
		bindings = append(bindings, lower, upper, i+1)
	}

	for i, upper := range after {
		lower := target - 1
		if i > 0 {
			lower = after[i-1]
		}

		cases.WriteString(" WHEN position > ? AND position < ? THEN position + ?")
		bindings = append(bindings, lower, upper, len(after)-i)
	}

	return db.Raw(fmt.Sprintf("CASE%s ELSE position END", cases.String()), bindings...)
}

func entriesOf(playlist models.Playlist) *model.Builder[models.PlaylistEntry] {
	return model.Related[models.PlaylistEntry](&playlist, "entries")
}
