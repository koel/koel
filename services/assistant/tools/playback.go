package tools

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"app/models"
	"app/repositories"
	"app/services/assistant/actions"
	"app/support"
)

const (
	defaultSongCount = 50
	mostSongs        = 500
	previewedSongs   = 20
	songsWithLyrics  = 50
)

type queueInput struct {
	Queue bool `json:"queue,omitempty" description:"If true, add the songs to the end of the current queue instead of playing them immediately. Default false (play immediately)."`
}

type countInput struct {
	Limit int  `json:"limit,omitempty" description:"Number of songs to play. Default 50"`
	Queue bool `json:"queue,omitempty" description:"If true, add the songs to the end of the current queue instead of playing them immediately. Default false (play immediately)."`
}

func songCount(wanted, fallback int) int {
	if wanted <= 0 {
		return fallback
	}

	return min(wanted, mostSongs)
}

// play says what the songs are in the reply, as in "Playing 3 songs."
func (prompt *Prompt) play(songs []models.Song, queue bool, subject string) string {
	prompt.Action = actions.PlaySongs{Songs: songs, Queue: queue}
	if queue {
		return fmt.Sprintf("Added %s to the queue.", subject)
	}

	return fmt.Sprintf("Playing %s.", subject)
}

func (prompt *Prompt) playSongsOnAlbum(ctx context.Context, album models.Album, queue bool) (string, error) {
	songs, err := repositories.GetSongsOnAlbum(ctx, prompt.Viewer, album)
	if err != nil {
		return "", err
	}

	if len(songs) == 0 {
		return fmt.Sprintf(`The album "%s" has no playable songs.`, album.Name()), nil
	}

	return prompt.play(songs, queue, fmt.Sprintf(`"%s" (%d songs)`, album.Name(), len(songs))), nil
}

func (prompt *Prompt) playSongsByArtist(ctx context.Context, artist models.Artist, queue bool) (string, error) {
	songs, err := repositories.GetSongsOfArtist(ctx, prompt.Viewer, artist)
	if err != nil {
		return "", err
	}

	if len(songs) == 0 {
		return fmt.Sprintf(`No songs by "%s" found in the library.`, artist.Name()), nil
	}

	return prompt.play(songs, queue, fmt.Sprintf("%d song(s) by %s", len(songs), artist.Name())), nil
}

type playAlbumInput struct {
	Name  string `json:"name" description:"The album name (or partial name) to search for"`
	Queue bool   `json:"queue,omitempty" description:"If true, add the songs to the end of the current queue instead of playing them immediately. Default false (play immediately)."`
}

func (prompt *Prompt) playAlbum(ctx context.Context, input playAlbumInput) (string, error) {
	album, err := prompt.albumNamed(ctx, input.Name)
	if err != nil {
		return "", err
	}

	if album == nil {
		return fmt.Sprintf(`No album matching "%s" found.`, input.Name), nil
	}

	return prompt.playSongsOnAlbum(ctx, *album, input.Queue)
}

type playArtistInput struct {
	Name  string `json:"name" description:"The artist name (or partial name) to search for"`
	Queue bool   `json:"queue,omitempty" description:"If true, add the songs to the end of the current queue instead of playing them immediately. Default false (play immediately)."`
}

func (prompt *Prompt) playArtist(ctx context.Context, input playArtistInput) (string, error) {
	artist, err := prompt.artistNamed(ctx, input.Name)
	if err != nil {
		return "", err
	}

	if artist == nil {
		return fmt.Sprintf(`No artist matching "%s" found.`, input.Name), nil
	}

	return prompt.playSongsByArtist(ctx, artist.Artist, input.Queue)
}

func (prompt *Prompt) playFavorites(ctx context.Context, input queueInput) (string, error) {
	songs, err := repositories.GetFavoriteSongs(ctx, prompt.Viewer)
	if err != nil {
		return "", err
	}

	songs = slices.DeleteFunc(songs, models.Song.IsEpisode)
	if len(songs) == 0 {
		return "You have no favorite songs yet.", nil
	}

	return prompt.play(songs, input.Queue, fmt.Sprintf("%d favorite song(s)", len(songs))), nil
}

func (prompt *Prompt) playLeastPlayed(ctx context.Context, input countInput) (string, error) {
	songs, err := repositories.GetLeastPlayedSongs(ctx, prompt.Viewer, songCount(input.Limit, defaultSongCount))
	if err != nil {
		return "", err
	}

	if len(songs) == 0 {
		return "No songs found in the library.", nil
	}

	return prompt.play(songs, input.Queue, fmt.Sprintf("%d rarely or never played song(s)", len(songs))), nil
}

func (prompt *Prompt) playMostPlayed(ctx context.Context, input countInput) (string, error) {
	songs, err := repositories.GetMostPlayedSongs(ctx, prompt.Viewer, songCount(input.Limit, defaultSongCount))
	if err != nil {
		return "", err
	}

	if len(songs) == 0 {
		return "No play history found yet.", nil
	}

	return prompt.play(songs, input.Queue, fmt.Sprintf("your top %d most played song(s)", len(songs))), nil
}

func (prompt *Prompt) playRecentlyAdded(ctx context.Context, input countInput) (string, error) {
	songs, err := repositories.GetRecentlyAddedSongs(ctx, prompt.Viewer, songCount(input.Limit, defaultSongCount))
	if err != nil {
		return "", err
	}

	if len(songs) == 0 {
		return "No songs found in the library.", nil
	}

	return prompt.play(songs, input.Queue, fmt.Sprintf("%d recently added song(s)", len(songs))), nil
}

func (prompt *Prompt) playRecentlyPlayed(ctx context.Context, input countInput) (string, error) {
	songs, err := repositories.GetRecentlyPlayedSongs(ctx, prompt.Viewer, songCount(input.Limit, defaultSongCount))
	if err != nil {
		return "", err
	}

	if len(songs) == 0 {
		return "No recently played songs found.", nil
	}

	return prompt.play(songs, input.Queue, fmt.Sprintf("%d recently played song(s)", len(songs))), nil
}

func (prompt *Prompt) playMostPlayedAlbum(ctx context.Context, input queueInput) (string, error) {
	album, err := first(repositories.GetMostPlayedAlbums(ctx, prompt.Viewer, 1))
	if err != nil {
		return "", err
	}

	if album == nil {
		return "No play history found yet.", nil
	}

	return prompt.playSongsOnAlbum(ctx, *album, input.Queue)
}

func (prompt *Prompt) playMostPlayedArtist(ctx context.Context, input queueInput) (string, error) {
	artist, err := first(repositories.GetMostPlayedArtists(ctx, prompt.Viewer, 1))
	if err != nil {
		return "", err
	}

	if artist == nil {
		return "No play history found yet.", nil
	}

	return prompt.playSongsByArtist(ctx, artist.Artist, input.Queue)
}

func (prompt *Prompt) playRecentlyAddedAlbum(ctx context.Context, input queueInput) (string, error) {
	album, err := first(repositories.GetRecentlyAddedAlbums(ctx, prompt.Viewer, 1))
	if err != nil {
		return "", err
	}

	if album == nil {
		return "No albums found in the library.", nil
	}

	return prompt.playSongsOnAlbum(ctx, *album, input.Queue)
}

func (prompt *Prompt) playRecentlyAddedArtist(ctx context.Context, input queueInput) (string, error) {
	artist, err := first(repositories.GetRecentlyAddedArtists(ctx, prompt.Viewer, 1))
	if err != nil {
		return "", err
	}

	if artist == nil {
		return "No artists found in the library.", nil
	}

	return prompt.playSongsByArtist(ctx, artist.Artist, input.Queue)
}

type playSongsInput struct {
	Query string `json:"query" description:"Search keywords to find songs (e.g. artist name, song title, album name)"`
	Limit int    `json:"limit,omitempty" description:"Maximum number of songs to return. Default 50"`
	Queue bool   `json:"queue,omitempty" description:"If true, add the songs to the end of the current queue instead of playing them immediately. Default false (play immediately)."`
}

func (prompt *Prompt) playSongs(ctx context.Context, input playSongsInput) (string, error) {
	songs, err := repositories.SearchSongs(ctx, prompt.Viewer, input.Query, repositories.Window{Limit: songCount(input.Limit, defaultSongCount)})
	if err != nil {
		return "", err
	}

	if len(songs) == 0 {
		return "No songs found matching the criteria.", nil
	}

	reply := prompt.play(songs, input.Queue, fmt.Sprintf("%d song(s)", len(songs)))
	if input.Queue {
		return reply, nil
	}

	return fmt.Sprintf("Found %d song(s) and queued them for playback.", len(songs)), nil
}

type playGenreInput struct {
	Genre string `json:"genre" description:"The genre name (e.g. rock, jazz, pop, classical)"`
	Limit int    `json:"limit,omitempty" description:"Maximum number of songs to return. Default 50"`
	Queue bool   `json:"queue,omitempty" description:"If true, add the songs to the end of the current queue instead of playing them immediately. Default false (play immediately)."`
}

func (prompt *Prompt) playSongsInGenre(ctx context.Context, input playGenreInput) (string, error) {
	genre, err := repositories.FindGenreMatching(ctx, input.Genre)
	if err != nil {
		return "", err
	}

	if genre == nil {
		return fmt.Sprintf(`No genre matching "%s" found in the library.`, input.Genre), nil
	}

	songs, err := repositories.GetSongsInGenre(ctx, prompt.Viewer, genre, songCount(input.Limit, defaultSongCount), true)
	if err != nil {
		return "", err
	}

	if len(songs) == 0 {
		return fmt.Sprintf(`No songs found in the "%s" genre.`, genre.Name), nil
	}

	reply := prompt.play(songs, input.Queue, fmt.Sprintf("%d %s song(s)", len(songs), genre.Name))
	if input.Queue {
		return reply, nil
	}

	return fmt.Sprintf("Found %d %s song(s) and queued them for playback.", len(songs), genre.Name), nil
}

type playLyricsInput struct {
	Lyrics string `json:"lyrics" description:"The lyrics or phrase the user remembers. Can be partial or approximate."`
	Queue  bool   `json:"queue,omitempty" description:"If true, add the songs to the end of the current queue instead of playing them immediately. Default false (play immediately)."`
}

func (prompt *Prompt) playSongsByLyrics(ctx context.Context, input playLyricsInput) (string, error) {
	const noneFound = "No songs found with matching lyrics in the library."
	if strings.TrimSpace(input.Lyrics) == "" {
		return noneFound, nil
	}

	songs, err := repositories.SearchSongsByLyrics(ctx, prompt.Viewer, input.Lyrics, songsWithLyrics)
	if err != nil {
		return "", err
	}

	if len(songs) == 0 {
		return noneFound, nil
	}

	var titles []string
	for _, song := range songs[:min(len(songs), 5)] {
		titles = append(titles, song.Title())
	}

	prompt.Action = actions.PlaySongs{Songs: songs, Queue: input.Queue}
	outcome := "Queued for playback."
	if input.Queue {
		outcome = "Added to the queue."
	}

	return fmt.Sprintf("Found %d song(s) with matching lyrics: %s. %s", len(songs), strings.Join(titles, ", "), outcome), nil
}

type playSimilarInput struct {
	SongTitle string `json:"song_title,omitempty" description:"The title of the song to find similar songs for. If not provided, the currently playing song is used."`
	Preview   bool   `json:"preview,omitempty" description:"If true, list the songs without playing them. Use this when the user asks to discover or see similar songs. Default false."`
	Limit     int    `json:"limit,omitempty" description:"Maximum number of similar songs to return. Default 20 for preview, 50 for playback"`
	Queue     bool   `json:"queue,omitempty" description:"If true, add the songs to the end of the current queue instead of playing them immediately. Default false (play immediately)."`
}

func (prompt *Prompt) playSimilarSongs(ctx context.Context, input playSimilarInput) (string, error) {
	song, err := prompt.songNamed(ctx, input.SongTitle)
	if err != nil {
		return "", err
	}

	if song == nil {
		return "Could not determine which song to find similar songs for. Please specify a song title or make sure a song is currently playing.", nil
	}

	limit := songCount(input.Limit, defaultSongCount)
	if input.Preview {
		limit = songCount(input.Limit, previewedSongs)
	}

	songs, err := repositories.GetSongsSimilarTo(ctx, prompt.Viewer, []models.Song{*song}, limit)
	if err != nil {
		return "", err
	}

	if len(songs) == 0 {
		return fmt.Sprintf(`No similar songs found for "%s".`, song.Title()), nil
	}

	if !input.Preview {
		return prompt.play(songs, input.Queue, fmt.Sprintf(`%d song(s) similar to "%s"`, len(songs), song.Title())), nil
	}

	lines := make([]string, len(songs))
	for i, similar := range songs {
		lines[i] = fmt.Sprintf("%d. **%s** — %s", i+1, similar.Title(), support.ValueOf(similar.ArtistName))
	}
	prompt.Action = actions.SuggestSongs{Songs: songs, List: strings.Join(lines, "\n")}

	return fmt.Sprintf(`Found %d song(s) similar to "%s". Ask the user if they want to play or queue them.`, len(songs), song.Title()), nil
}
