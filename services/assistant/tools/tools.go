// Package tools is what the assistant can do for a user, with no more rights than the user has.
package tools

import (
	"context"
	"fmt"
	"runtime/debug"
	"strings"

	"charm.land/fantasy"

	"go.laravel.com"

	"app/config"
	"app/models"
	"app/repositories"
	"app/services/assistant/actions"
)

// Prompt is what the tools know about one request: who asks, what plays, and what the assistant did.
type Prompt struct {
	Viewer                repositories.Viewer
	Koel                  config.Koel
	SearchesWeb           bool
	CurrentSongID         string
	CurrentRadioStationID string
	// UserMessages is what the user wrote in the conversation, this request included.
	UserMessages []string
	// Action is the last one a tool took.
	Action actions.Action
}

// Tools is every tool that the enabled features allow.
func (prompt *Prompt) Tools() []fantasy.AgentTool {
	tools := []fantasy.AgentTool{
		define("AddToFavorites", "Add items to the user's favorites. Use this when the user wants to like, love, or favorite a song, album, artist, radio station, or podcast. Can favorite the currently playing song or search by name.", prompt.addToFavorites),
		define("AddToPlaylist", "Add songs to an existing playlist. Use this when the user wants to add a song or songs to a specific playlist by name. Can add the currently playing song or search for songs by title.", prompt.addToPlaylist),
		define("CreateSmartPlaylist", smartPlaylistDescription, prompt.createSmartPlaylist),
		define("DeletePlaylist", "Delete a playlist. Use this when the user wants to delete or remove a playlist entirely.", prompt.deletePlaylist),
		define("FindInLibrary", `List songs, albums or artists in the user's library without playing anything. Use this when the user asks whether they have something (e.g. "do I have anything by Björk?") or wants to see what matches (e.g. "which albums are from 1997?"). To find albums by release year, set from_year and to_year; add a query to narrow them down further.`, prompt.findInLibrary),
		define("GetAlbumInfo", "Get information about an album, including its description, track listing, and library stats. Use this when the user asks about an album or wants to know more about it.", prompt.describeAlbum),
		define("GetArtistInfo", `Get information about an artist, including their biography and library stats. Use this when the user asks about an artist, wants to know more about them, or asks "who is [artist]".`, prompt.describeArtist),
		define("GetCurrentSong", `Get information about what is currently playing (a song or a radio station). Use this when the user asks "what's playing", "what song is this", "current song", etc.`, prompt.describeCurrentSong),
		define("GetLibraryStats", "Get the size of the user's music library: how many songs, their total length, and the biggest genres. Use this when the user asks how much music they have, how long it would take to listen to everything, or which genres make up their library.", prompt.describeLibrary),
		define("GetListeningStats", "Get the user's listening statistics for a period: how much they listened, and their top songs, artists, albums and genres. Use this when the user asks what they listened to most, how much they listened, or who their top artists are. This only answers; it does not play anything.", prompt.describeListening),
		define("GetLyrics", "Get the lyrics of a song. Use this when the user wants to see or read the lyrics of a song. Can get lyrics for the currently playing song or search by title.", prompt.showLyrics),
		define("PlayAlbum", "Play all songs from a specific album. Use this when the user wants to listen to an album by name.", prompt.playAlbum),
		define("PlayArtist", "Play all songs by a specific artist. Use this when the user wants to listen to a particular artist.", prompt.playArtist),
		define("PlayFavorites", "Play the user's favorite (liked) songs. Use this when the user wants to listen to their favorites, liked songs, or loved songs.", prompt.playFavorites),
		define("PlayLeastPlayed", "Play songs the user has rarely or never listened to. Use this when the user wants to rediscover songs, listen to something they haven't heard, or play their least played tracks.", prompt.playLeastPlayed),
		define("PlayMostPlayed", "Play the user's most played songs. Use this when the user wants to listen to their top tracks, most listened, or most played songs.", prompt.playMostPlayed),
		define("PlayMostPlayedAlbum", "Play the user's most played (top) album. Use this when the user wants to listen to their favorite or most listened-to album.", prompt.playMostPlayedAlbum),
		define("PlayMostPlayedArtist", "Play all songs by the user's most played (top) artist. Use this when the user wants to listen to their favorite or most listened-to artist.", prompt.playMostPlayedArtist),
		define("PlayPlaylist", "Play all songs from a specific playlist. Use this when the user wants to listen to or play a playlist by name.", prompt.playPlaylist),
		define("PlayRecentlyAdded", "Play songs recently added to the user's library. Use this when the user wants to listen to new additions, recently added, or newly imported songs.", prompt.playRecentlyAdded),
		define("PlayRecentlyAddedAlbum", "Play the most recently added album in the user's library. Use this when the user wants to listen to the latest or newest album added.", prompt.playRecentlyAddedAlbum),
		define("PlayRecentlyAddedArtist", "Play all songs by the most recently added artist in the user's library. Use this when the user wants to listen to the latest or newest artist added.", prompt.playRecentlyAddedArtist),
		define("PlayRecentlyPlayed", "Play the user's recently played songs. Use this when the user wants to listen to what they played recently or heard last.", prompt.playRecentlyPlayed),
		define("PlaySimilarSongs", "Find and optionally play songs similar to a given song. Finds songs by the same artist or in the same genre. Set preview=true to list the songs without playing them (for discovery or recommendation requests). Set preview=false to play or queue them immediately.", prompt.playSimilarSongs),
		define("PlaySongs", "Search for songs in the user's music library and queue them for playback. Use this when the user wants to play, listen to, or queue songs. Construct a search query from the user's intent (e.g. artist name, song title, album name).", prompt.playSongs),
		define("PlaySongsByGenre", "Play songs from a specific genre. Use this when the user wants to listen to a genre like rock, jazz, pop, etc.", prompt.playSongsInGenre),
		define("PlaySongsByLyrics", "Search for songs by their lyrics and queue them for playback. Use this when the user remembers some lyrics but not the song title or artist. The lyrics do not need to be exact — partial or approximate phrases work.", prompt.playSongsByLyrics),
		define("RemoveFromFavorites", "Remove items from the user's favorites. Use this when the user wants to unlike, unlove, or unfavorite a song, album, artist, radio station, or podcast. Can unfavorite the currently playing song or search by name.", prompt.removeFromFavorites),
		define("RemoveFromPlaylist", "Remove songs from an existing playlist. Use this when the user wants to remove a song or songs from a specific playlist by name. Can remove the currently playing song or search for songs by title.", prompt.removeFromPlaylist),
		define("RenamePlaylist", "Rename an existing playlist. Use this when the user wants to change a playlist's name.", prompt.renamePlaylist),
		define("UpdateAlbumDetails", "Update album details such as name or release year. Use this when the user wants to rename an album or change its release year.", prompt.updateAlbum),
		define("UpdateArtistDetails", "Rename an artist. Use this when the user wants to change an artist's name.", prompt.renameArtist),
		define("UpdateSongLyrics", "Update or add lyrics to a song. Use this after searching the web for lyrics to save them to the song in the library. Can target the currently playing song or find a song by title. When searching for lyrics, prefer synchronized/LRC format (with timestamps like [00:12.34]) over plain text lyrics, as Koel supports synced lyrics playback.", prompt.updateLyrics),
	}

	if prompt.Koel.UsesRadio {
		tools = append(tools,
			define("AddRadioStation", "Add a new radio station. Use this when the user wants to add a radio station with a streaming URL.", prompt.addRadioStation),
			define("PlayRadioStation", "Play or stream a radio station by name. Use this when the user wants to listen to, play, or stream a radio station.", prompt.playRadioStation),
		)
	}

	if prompt.Koel.UsesPodcasts {
		tools = append(tools,
			define("SubscribeToPodcast", "Subscribe the user to a podcast by its feed URL or Apple Podcasts link. Use this when the user wants to subscribe to or add a podcast. The user must provide the URL; podcasts cannot be found by name.", prompt.subscribeToPodcast),
			define("PlayLatestPodcastEpisode", "Play the newest episode of a podcast the user is subscribed to. Use this when the user wants to hear the latest or newest episode of a podcast.", prompt.playLatestEpisode),
			define("ResumePodcast", "Continue the podcast episode the user last listened to, from where they stopped. Use this when the user wants to resume, continue, or pick up a podcast where they left off.", prompt.resumePodcast),
		)
	}

	return tools
}

const failed = "This failed because of a problem on the Koel server."

// define reports a tool's errors and tells the lab nothing about them.
func define[T any](name, description string, run func(ctx context.Context, input T) (string, error)) fantasy.AgentTool {
	return fantasy.NewAgentTool(name, description, func(ctx context.Context, input T, _ fantasy.ToolCall) (response fantasy.ToolResponse, _ error) {
		defer func() {
			if reason := recover(); reason != nil {
				laravel.Report(ctx, fmt.Errorf("the assistant's tool %s panicked: %v\n%s", name, reason, debug.Stack()))
				response = fantasy.NewTextErrorResponse(failed)
			}
		}()

		reply, err := run(ctx, input)
		if err != nil {
			if ctx.Err() == nil {
				laravel.Report(ctx, fmt.Errorf("the assistant's tool %s: %w", name, err))
			}

			return fantasy.NewTextErrorResponse(failed), nil
		}

		return fantasy.NewTextResponse(reply), nil
	})
}

// currentSong is nil when nothing plays, or a song the user may not access.
func (prompt *Prompt) currentSong(ctx context.Context) (*models.Song, error) {
	if prompt.CurrentSongID == "" {
		return nil, nil
	}

	return repositories.FindSongForViewer(ctx, prompt.Viewer, prompt.CurrentSongID)
}

// songsNamed is the best matches, or the song playing without a query.
func (prompt *Prompt) songsNamed(ctx context.Context, query string, limit int) ([]models.Song, error) {
	if strings.TrimSpace(query) != "" {
		return repositories.SearchSongs(ctx, prompt.Viewer, query, repositories.Window{Limit: limit})
	}

	song, err := prompt.currentSong(ctx)
	if song == nil || err != nil {
		return nil, err
	}

	return []models.Song{*song}, nil
}

func (prompt *Prompt) songNamed(ctx context.Context, query string) (*models.Song, error) {
	return first(prompt.songsNamed(ctx, query, 1))
}

func first[T any](found []T, err error) (*T, error) {
	if len(found) == 0 || err != nil {
		return nil, err
	}

	return &found[0], nil
}

func textOf(text *string) string {
	if text == nil {
		return ""
	}

	return *text
}
