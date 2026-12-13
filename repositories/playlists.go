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
		Scope(viewer.accessiblePlaylists).
		Scope(withMembersAndFoldersOf(viewer.User)).
		Get(ctx)
}

func GetPlaylistsOwnedBy(ctx context.Context, user models.User) ([]models.Playlist, error) {
	return model.Query[models.Playlist]().
		WhereHas("owners", func(owners *model.Builder[models.PlaylistMember]) *model.Builder[models.PlaylistMember] {
			return owners.WhereEq("users.id", user.ID)
		}).
		Get(ctx)
}

func CountAccessiblePlaylists(ctx context.Context, viewer Viewer, ids []string) (int, error) {
	return model.Query[models.Playlist]().Scope(viewer.accessiblePlaylists).WhereIn("id", ids).Count(ctx)
}

func (viewer Viewer) accessiblePlaylists(playlists *model.Builder[models.Playlist]) *model.Builder[models.Playlist] {
	return playlists.WhereHas("users", func(members *model.Builder[models.User]) *model.Builder[models.User] {
		members = members.WhereEq("users.id", viewer.ID)
		if viewer.IsPlus {
			return members
		}

		return members.WhereEq("playlist_user.role", enums.PlaylistOwner)
	})
}

// GetPlaylistForUser is the playlist with its members, and the folder the user filed it in.
func GetPlaylistForUser(ctx context.Context, user models.User, id string) (models.Playlist, error) {
	return orModelNotFound(model.Query[models.Playlist]().Scope(withMembersAndFoldersOf(user)).Find(ctx, id))
}

// LockPlaylist keeps other transactions from locking the playlist until this one ends.
func LockPlaylist(ctx context.Context, id string) error {
	_, err := model.Query[models.Playlist]().LockForUpdate().Find(ctx, id)

	return err
}

func GetPlaylistWithMembers(ctx context.Context, id string) (models.Playlist, error) {
	return model.Query[models.Playlist]().With("owners", "collaborators").Find(ctx, id)
}

func withMembersAndFoldersOf(user models.User) func(*model.Builder[models.Playlist]) *model.Builder[models.Playlist] {
	return func(playlists *model.Builder[models.Playlist]) *model.Builder[models.Playlist] {
		return playlists.
			With("owners", "collaborators").
			WithQuery("folders", ofUser[models.PlaylistFolder](user))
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

	songsByID := make(map[string]models.Song, len(songs))
	for _, song := range songs {
		songsByID[song.ID] = song
	}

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
		WhereHas("playlists", func(playlists *model.Builder[models.Playlist]) *model.Builder[models.Playlist] {
			return playlists.WhereIn("playlists.id", playlistIDs)
		}).
		Pluck[string](ctx, "id")
}

func GetPlaylistCollaborationToken(ctx context.Context, token string) (models.PlaylistCollaborationToken, error) {
	return orModelNotFound(model.Query[models.PlaylistCollaborationToken]().WhereEq("token", token).First(ctx))
}
