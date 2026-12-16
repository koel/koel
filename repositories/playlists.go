package repositories

import (
	"context"
	"slices"

	"go.laravel.com/model"

	"app/enums"
	"app/models"
)

// PlaylistSong is a song in a standard playlist, with who added it and when.
type PlaylistSong struct {
	Song  models.Song
	Entry models.PlaylistEntry
}

// GetPlaylistsOfViewer is the playlists the viewer owns, and on Koel Plus the ones the viewer collaborates on too.
func GetPlaylistsOfViewer(ctx context.Context, viewer Viewer) ([]models.Playlist, error) {
	return model.Query[models.Playlist]().
		Scope(accessiblePlaylists(viewer)).
		Scope(withMembersAndFoldersOf(viewer.User)).
		Get(ctx)
}

func GetPlaylistsOwnedBy(ctx context.Context, user models.User) ([]models.Playlist, error) {
	return model.Query[models.Playlist]().
		HasWhere("users", func(members *model.Builder[models.User]) *model.Builder[models.User] {
			return members.WhereEq("users.id", user.ID).WhereEq("playlist_user.role", enums.PlaylistOwner)
		}).
		Get(ctx)
}

func CountAccessiblePlaylists(ctx context.Context, viewer Viewer, ids []string) (int, error) {
	return model.Query[models.Playlist]().Scope(accessiblePlaylists(viewer)).WhereIn("id", ids).Count(ctx)
}

func accessiblePlaylists(viewer Viewer) func(*model.Builder[models.Playlist]) *model.Builder[models.Playlist] {
	return func(playlists *model.Builder[models.Playlist]) *model.Builder[models.Playlist] {
		return playlists.HasWhere("users", func(members *model.Builder[models.User]) *model.Builder[models.User] {
			members = members.WhereEq("users.id", viewer.ID)
			if viewer.IsPlus {
				return members
			}

			return members.WhereEq("playlist_user.role", enums.PlaylistOwner)
		})
	}
}

// PlaylistTotals counts only the songs that the viewer may access.
type PlaylistTotals struct {
	SongCount int64
	Length    float64
}

func GetPlaylistTotals(ctx context.Context, viewer Viewer, playlists []models.Playlist) (map[string]PlaylistTotals, error) {
	totals := make(map[string]PlaylistTotals, len(playlists))
	for chunk := range chunksOfIDs(playlists, func(playlist models.Playlist) string { return playlist.ID }) {
		found, err := model.Query[models.Song]().
			Scope(AccessibleSongs(viewer)).
			Join("playlist_song", "playlist_song.song_id", "=", "id").
			WhereIn("playlist_song.playlist_id", chunk).
			GroupBy("playlist_song.playlist_id").
			Select("playlist_song.playlist_id").
			SelectRaw("COUNT(*) AS song_count, SUM(songs.length) AS length").
			Get[struct {
			PlaylistID string
			PlaylistTotals
		}](ctx)
		if err != nil {
			return nil, err
		}

		for _, playlist := range found {
			totals[playlist.PlaylistID] = playlist.PlaylistTotals
		}
	}

	for _, playlist := range playlists {
		if !playlist.IsSmart() {
			continue
		}

		lengths, err := getLengthsInSmartPlaylist(ctx, viewer, playlist)
		if err != nil {
			return nil, err
		}

		total := PlaylistTotals{SongCount: int64(len(lengths))}
		for _, length := range lengths {
			total.Length += length
		}
		totals[playlist.ID] = total
	}

	return totals, nil
}

// GetPlaylistForUser is the playlist with its members, and the folder the user filed it in.
func GetPlaylistForUser(ctx context.Context, user models.User, id string) (models.Playlist, error) {
	return orModelNotFound(model.Query[models.Playlist]().Scope(withMembersAndFoldersOf(user)).Find(ctx, id))
}

// FindPlaylistForUser is nil when there is no such playlist.
func FindPlaylistForUser(ctx context.Context, user models.User, id string) (*models.Playlist, error) {
	return optional(model.Query[models.Playlist]().Scope(withMembersAndFoldersOf(user)).Find(ctx, id))
}

// LockPlaylist keeps other transactions from locking the playlist until this one ends.
func LockPlaylist(ctx context.Context, id string) error {
	_, err := model.Query[models.Playlist]().LockForUpdate().Find(ctx, id)

	return err
}

func GetPlaylistWithMembers(ctx context.Context, id string) (models.Playlist, error) {
	return model.Query[models.Playlist]().With("users").Find(ctx, id)
}

func withMembersAndFoldersOf(user models.User) func(*model.Builder[models.Playlist]) *model.Builder[models.Playlist] {
	return func(playlists *model.Builder[models.Playlist]) *model.Builder[models.Playlist] {
		return playlists.
			With("users").
			WithWhere("folders", ofUser[models.PlaylistFolder](user))
	}
}

// GetLastPositionInPlaylist is 0 for an empty playlist.
func GetLastPositionInPlaylist(ctx context.Context, playlist models.Playlist) (int64, error) {
	last, err := entriesOf(playlist).Max[*int64](ctx, "position")
	if last == nil || err != nil {
		return 0, err
	}

	return *last, nil
}

// GetPositionsInPlaylist is where each of the songs the playlist holds is, by song ID.
func GetPositionsInPlaylist(ctx context.Context, playlist models.Playlist, songIDs []string) (map[string]int64, error) {
	entries, err := getByIDs(ctx, entriesOf(playlist), "song_id", songIDs)
	if err != nil {
		return nil, err
	}

	positions := make(map[string]int64, len(entries))
	for _, entry := range entries {
		positions[entry.SongID] = entry.Position
	}

	return positions, nil
}

// GetSongsOfStandardPlaylist is the songs the viewer may access, in the playlist's order.
func GetSongsOfStandardPlaylist(ctx context.Context, viewer Viewer, playlist models.Playlist) ([]PlaylistSong, error) {
	entries, err := entriesOf(playlist).With("user").OrderBy("position").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	return withSongs(ctx, viewer, entries)
}

// GetSongLengthsOfStandardPlaylist is GetSongsOfStandardPlaylist as song lengths.
func GetSongLengthsOfStandardPlaylist(ctx context.Context, viewer Viewer, playlist models.Playlist) ([]SongLength, error) {
	return getSongLengths(ctx, model.Query[models.Song]().
		Scope(AccessibleSongs(viewer)).
		Join("playlist_song", "playlist_song.song_id", "=", "id").
		WhereEq("playlist_song.playlist_id", playlist.ID).
		OrderBy("playlist_song.position").
		OrderBy("playlist_song.id"))
}

// GetSongsInPlaylist is the songs among the IDs that the playlist holds.
func GetSongsInPlaylist(ctx context.Context, viewer Viewer, playlist models.Playlist, songIDs []string) ([]PlaylistSong, error) {
	entries, err := getByIDs(ctx, entriesOf(playlist).With("user"), "song_id", songIDs)
	if err != nil {
		return nil, err
	}

	return withSongs(ctx, viewer, entries)
}

func withSongs(ctx context.Context, viewer Viewer, entries []models.PlaylistEntry) ([]PlaylistSong, error) {
	var ids []string
	for _, entry := range entries {
		ids = append(ids, entry.SongID)
	}
	slices.Sort(ids)

	songs, err := GetAccessibleSongs(ctx, viewer, slices.Compact(ids))
	if err != nil {
		return nil, err
	}

	songsByID := keyBy(songs, func(song models.Song) string { return song.ID })

	var playlistSongs []PlaylistSong
	for _, entry := range entries {
		if song, ok := songsByID[entry.SongID]; ok {
			playlistSongs = append(playlistSongs, PlaylistSong{Song: song, Entry: entry})
		}
	}

	return playlistSongs, nil
}

func entriesOf(playlist models.Playlist) *model.Builder[models.PlaylistEntry] {
	return model.Related[models.PlaylistEntry](&playlist, "entries")
}

func GetPlaylistFoldersOfUser(ctx context.Context, userID int64) ([]models.PlaylistFolder, error) {
	return model.Query[models.PlaylistFolder]().WhereEq("user_id", userID).Get(ctx)
}

// GetIDsOfFoldersHoldingPlaylists is the user's folders that hold any of the playlists.
func GetIDsOfFoldersHoldingPlaylists(ctx context.Context, userID int64, playlistIDs []string) ([]string, error) {
	return model.Query[models.PlaylistFolder]().
		WhereEq("user_id", userID).
		HasWhere("playlists", func(playlists *model.Builder[models.Playlist]) *model.Builder[models.Playlist] {
			return playlists.WhereIn("playlists.id", playlistIDs)
		}).
		Pluck[string](ctx, "id")
}

func GetPlaylistCollaborationToken(ctx context.Context, token string) (models.PlaylistCollaborationToken, error) {
	return orModelNotFound(model.Query[models.PlaylistCollaborationToken]().WhereEq("token", token).First(ctx))
}
