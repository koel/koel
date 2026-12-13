package library

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/repositories"
)

func PublicizeSongs(ctx context.Context, songs []models.Song) error {
	if err := setSongsPublic(ctx, idsOf(songs), true); err != nil {
		return err
	}

	return dispatchLibraryChangeOfOwners(ctx, songs)
}

// PrivatizeSongs keeps the songs a collaborative playlist shares public, and gives the IDs of the others.
func PrivatizeSongs(ctx context.Context, songs []models.Song) ([]string, error) {
	ids := idsOf(songs)
	shared, err := repositories.GetSongIDsInCollaborativePlaylists(ctx, ids)
	if err != nil {
		return nil, err
	}

	ids = slices.DeleteFunc(ids, func(id string) bool { return slices.Contains(shared, id) })
	if err := setSongsPublic(ctx, ids, false); err != nil {
		return nil, err
	}

	return ids, dispatchLibraryChangeOfOwners(ctx, songs)
}

// PublicizePlaylistSongsOf lets the playlist's members play the songs of the owner's that it holds.
func PublicizePlaylistSongsOf(ctx context.Context, playlist models.Playlist, owner models.User) error {
	inPlaylist := db.Table("playlist_song").
		WhereColumn("playlist_song.song_id", "=", "songs.id").
		WhereEq("playlist_song.playlist_id", playlist.ID)

	_, err := model.Query[models.Song]().
		WhereEq("owner_id", owner.ID).
		WhereEq("is_public", false).
		WhereExists(inPlaylist).
		Update(ctx, db.Values{"is_public": true})
	if err != nil {
		return err
	}

	return MarkChanged(ctx)
}

func setSongsPublic(ctx context.Context, ids []string, public bool) error {
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		_, err := model.Query[models.Song]().WhereIn("id", chunk).Update(ctx, db.Values{"is_public": public})
		if err != nil {
			return err
		}
	}

	return nil
}

// hidingAttempts is for MariaDB, which deadlocks when requests hide the same songs at once.
const hidingAttempts = 3

// HideSongs leaves the songs out of the user's lists. Ones the user hid before stay as they are.
func HideSongs(ctx context.Context, user models.User, ids []string) error {
	now := date.Now(ctx)

	for chunk := range slices.Chunk(ids, idsPerQuery) {
		rows := make([]db.Values, len(chunk))
		for i, id := range chunk {
			rows[i] = db.Values{"user_id": user.ID, "song_id": id, "created_at": now, "updated_at": now}
		}

		err := db.TransactionWithAttempts(ctx, hidingAttempts, func(ctx context.Context) error {
			_, err := db.Table("hidden_songs").InsertOrIgnore(ctx, rows...)

			return err
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func UnhideSongs(ctx context.Context, user models.User, ids []string) error {
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		_, err := model.Query[models.HiddenSong]().WhereEq("user_id", user.ID).WhereIn("song_id", chunk).Delete(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}

func idsOf(songs []models.Song) []string {
	ids := make([]string, len(songs))
	for i, song := range songs {
		ids[i] = song.ID
	}

	return ids
}
