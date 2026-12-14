package tools

import (
	"context"
	"fmt"

	"go.laravel.com/auth"

	"app/models"
	"app/policies"
	"app/services/assistant/actions"
	"app/services/library"
	"app/support"
)

const songNotFound = "Could not find the song. Please specify a title or make sure a song is currently playing."

type lyricsInput struct {
	Query string `json:"query,omitempty" description:"Search keywords to find a specific song by title. Only provide this when the user explicitly names a different song. Omit this parameter to use the currently playing song."`
}

func (prompt *Prompt) showLyrics(ctx context.Context, input lyricsInput) (string, error) {
	song, err := prompt.songNamed(ctx, input.Query)
	if err != nil {
		return "", err
	}

	if song == nil {
		return songNotFound, nil
	}

	lyrics := song.Lyrics()
	if lyrics == "" {
		reply := fmt.Sprintf(`No lyrics available for "%s" by %s.`, song.Title(), support.ValueOf(song.ArtistName))
		if prompt.SearchesWeb {
			reply += " Ask the user if they would like you to search the web for the lyrics."
		}

		return reply, nil
	}
	prompt.Action = actions.ShowLyrics{Lyrics: lyrics}

	return fmt.Sprintf(`Here are the lyrics for "%s" by %s.`, song.Title(), support.ValueOf(song.ArtistName)), nil
}

type newLyricsInput struct {
	Lyrics string `json:"lyrics" description:"The lyrics text to save."`
	Query  string `json:"query,omitempty" description:"Search keywords to find the song. If omitted, the currently playing song will be used."`
}

func (prompt *Prompt) updateLyrics(ctx context.Context, input newLyricsInput) (string, error) {
	song, err := prompt.songNamed(ctx, input.Query)
	if err != nil {
		return "", err
	}

	if song == nil {
		return songNotFound, nil
	}

	mayEdit, err := auth.Can(ctx, policies.EditSongs([]models.Song{*song}))
	if err != nil {
		return "", err
	}

	if !mayEdit {
		return fmt.Sprintf(`You don't have permission to edit the lyrics of "%s".`, song.Title()), nil
	}

	if err := library.UpdateLyrics(ctx, song, input.Lyrics); err != nil {
		return "", err
	}
	prompt.Action = actions.UpdateLyrics{Song: *song}

	return fmt.Sprintf(`Here are the lyrics for "%s" by %s.`, song.Title(), support.ValueOf(song.ArtistName)), nil
}
