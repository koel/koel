package tools

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/auth"

	"app/models"
	"app/policies"
	"app/repositories"
	"app/services/assistant/actions"
	"app/services/playlists"
)

// playlistsNamed prefers the playlists of exactly that name over the ones whose name contains it.
func (prompt *Prompt) playlistsNamed(ctx context.Context, name string) ([]models.Playlist, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return nil, nil
	}

	accessible, err := repositories.GetPlaylistsOfViewer(ctx, prompt.Viewer)
	if err != nil {
		return nil, err
	}

	var exact, partial []models.Playlist
	for _, playlist := range accessible {
		switch candidate := strings.ToLower(playlist.Name); {
		case candidate == name:
			exact = append(exact, playlist)
		case strings.Contains(candidate, name):
			partial = append(partial, playlist)
		}
	}

	if len(exact) > 0 {
		return exact, nil
	}

	slices.SortFunc(partial, func(a, b models.Playlist) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})

	return partial, nil
}

// onlyPlaylistNamed asks which one the user means rather than change the wrong one.
func (prompt *Prompt) onlyPlaylistNamed(ctx context.Context, name string) (*models.Playlist, string, error) {
	found, err := prompt.playlistsNamed(ctx, name)
	if err != nil {
		return nil, "", err
	}

	switch len(found) {
	case 0:
		return nil, noPlaylistNamed(name), nil
	case 1:
		return &found[0], "", nil
	}

	names := describeEach(found[:min(len(found), mostFound)], func(playlist models.Playlist) string { return playlist.Name })

	return nil, sections(list(fmt.Sprintf(`Several playlists match "%s"`, name), names), "Ask the user which one they mean."), nil
}

func noPlaylistNamed(name string) string {
	return fmt.Sprintf(`No playlist matching "%s" found.`, name)
}

type playPlaylistInput struct {
	Name  string `json:"name" description:"The playlist name (or partial name) to search for"`
	Queue bool   `json:"queue,omitempty" description:"If true, add the songs to the end of the current queue instead of playing them immediately. Default false (play immediately)."`
}

func (prompt *Prompt) playPlaylist(ctx context.Context, input playPlaylistInput) (string, error) {
	playlist, err := first(prompt.playlistsNamed(ctx, input.Name))
	if err != nil {
		return "", err
	}

	if playlist == nil {
		return noPlaylistNamed(input.Name), nil
	}

	songs, err := prompt.songsOfPlaylist(ctx, *playlist)
	if err != nil {
		return "", err
	}

	if len(songs) == 0 {
		return fmt.Sprintf(`The playlist "%s" has no songs.`, playlist.Name), nil
	}

	return prompt.play(songs, input.Queue, fmt.Sprintf(`"%s" (%d songs)`, playlist.Name, len(songs))), nil
}

func (prompt *Prompt) songsOfPlaylist(ctx context.Context, playlist models.Playlist) ([]models.Song, error) {
	if playlist.IsSmart() {
		return repositories.GetSongsOfSmartPlaylist(ctx, prompt.Viewer, playlist)
	}

	entries, err := repositories.GetSongsOfStandardPlaylist(ctx, prompt.Viewer, playlist)
	songs := make([]models.Song, len(entries))
	for i, entry := range entries {
		songs[i] = entry.Song
	}

	return songs, err
}

type addToPlaylistInput struct {
	PlaylistName string `json:"playlist_name" description:"The name (or partial name) of the playlist to add songs to"`
	SongQuery    string `json:"song_query,omitempty" description:"Search keywords to find songs to add. If omitted, the currently playing song will be added."`
}

func (prompt *Prompt) addToPlaylist(ctx context.Context, input addToPlaylistInput) (string, error) {
	playlist, songs, problem, err := prompt.playlistAndSongs(ctx, input.PlaylistName, input.SongQuery, "add songs to", "add")
	if problem != "" || err != nil {
		return problem, err
	}

	if err := playlists.AddSongs(ctx, *playlist, prompt.Viewer.User, idsOf(songs), prompt.Viewer.IsPlus); err != nil {
		return "", err
	}
	prompt.Action = actions.AddToPlaylist{Songs: songs, Playlist: *playlist}

	return fmt.Sprintf(`Added %s to "%s".`, titleOrCount(songs), playlist.Name), nil
}

type removeFromPlaylistInput struct {
	PlaylistName string `json:"playlist_name" description:"The name (or partial name) of the playlist to remove songs from"`
	SongQuery    string `json:"song_query,omitempty" description:"Search keywords to find songs to remove. If omitted, the currently playing song will be removed."`
}

func (prompt *Prompt) removeFromPlaylist(ctx context.Context, input removeFromPlaylistInput) (string, error) {
	playlist, songs, problem, err := prompt.playlistAndSongs(ctx, input.PlaylistName, input.SongQuery, "remove songs from", "remove")
	if problem != "" || err != nil {
		return problem, err
	}

	if err := playlists.RemoveSongs(ctx, *playlist, prompt.Viewer.User, idsOf(songs)); err != nil {
		return "", err
	}
	prompt.Action = actions.RemoveFromPlaylist{Songs: songs, Playlist: *playlist}

	return fmt.Sprintf(`Removed %s from "%s".`, titleOrCount(songs), playlist.Name), nil
}

// playlistAndSongs is a playlist whose songs the user may change, and the songs they named.
func (prompt *Prompt) playlistAndSongs(ctx context.Context, name, query, change, verb string) (playlist *models.Playlist, songs []models.Song, problem string, err error) {
	if playlist, err = first(prompt.playlistsNamed(ctx, name)); err != nil {
		return nil, nil, "", err
	}

	if playlist == nil {
		return nil, nil, noPlaylistNamed(name), nil
	}

	mayChange, err := auth.Can(ctx, policies.CollaborateOnPlaylist(playlist))
	if err != nil {
		return nil, nil, "", err
	}

	if !mayChange {
		return nil, nil, fmt.Sprintf(`You don't have permission to %s "%s".`, change, playlist.Name), nil
	}

	if playlist.IsSmart() {
		return nil, nil, fmt.Sprintf(`Cannot %s "%s" because it's a smart playlist with automatic rules.`, change, playlist.Name), nil
	}

	if songs, err = prompt.songsNamed(ctx, query, songsPerRequest); err != nil {
		return nil, nil, "", err
	}

	if len(songs) == 0 {
		return nil, nil, fmt.Sprintf("Could not find any songs to %s. Please specify a song title or make sure a song is currently playing.", verb), nil
	}

	return playlist, songs, "", nil
}

func idsOf(songs []models.Song) []string {
	return describeEach(songs, func(song models.Song) string { return song.ID })
}

func titleOrCount(songs []models.Song) string {
	if len(songs) == 1 {
		return fmt.Sprintf(`"%s"`, songs[0].Title())
	}

	return fmt.Sprintf("%d song(s)", len(songs))
}

type playlistNameInput struct {
	PlaylistName string `json:"playlist_name" description:"The name (or partial name) of the playlist to delete"`
}

func (prompt *Prompt) deletePlaylist(ctx context.Context, input playlistNameInput) (string, error) {
	playlist, problem, err := prompt.onlyPlaylistNamed(ctx, input.PlaylistName)
	if problem != "" || err != nil {
		return problem, err
	}

	owns, err := auth.Can(ctx, policies.OwnPlaylist(playlist))
	if err != nil {
		return "", err
	}

	if !owns {
		return fmt.Sprintf(`You don't have permission to delete "%s".`, playlist.Name), nil
	}

	if err := playlists.Delete(ctx, playlist); err != nil {
		return "", err
	}

	return fmt.Sprintf(`Deleted the playlist "%s".`, playlist.Name), nil
}

type playlistNamesInput struct {
	CurrentName string `json:"current_name" description:"The current name (or partial name) of the playlist to rename"`
	NewName     string `json:"new_name" description:"The new name for the playlist"`
}

func (prompt *Prompt) renamePlaylist(ctx context.Context, input playlistNamesInput) (string, error) {
	playlist, problem, err := prompt.onlyPlaylistNamed(ctx, input.CurrentName)
	if problem != "" || err != nil {
		return problem, err
	}

	owns, err := auth.Can(ctx, policies.OwnPlaylist(playlist))
	if err != nil {
		return "", err
	}

	if !owns {
		return fmt.Sprintf(`You don't have permission to rename "%s".`, playlist.Name), nil
	}

	if strings.TrimSpace(input.NewName) == "" {
		return playlistNeedsName, nil
	}

	oldName := playlist.Name
	if err := playlists.Apply(ctx, playlist, prompt.Viewer.User, playlists.Edit{Name: &input.NewName}, prompt.Viewer.IsPlus); err != nil {
		return "", err
	}

	return fmt.Sprintf(`Renamed "%s" to "%s".`, oldName, input.NewName), nil
}

const playlistNeedsName = "A playlist needs a name."
