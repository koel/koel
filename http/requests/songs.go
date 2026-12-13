package requests

import (
	"fmt"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/services/library"
	"app/values"
)

type SongIDs struct {
	IDs []string `json:"ids"`
}

type ExistingSongs struct {
	Songs []string `json:"songs"`
}

func (input *ExistingSongs) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Songs, rule.Required, songsExist))
}

type DeleteSongs struct {
	Songs []string `json:"songs"`
}

func (input *DeleteSongs) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Songs, rule.Required, songsExistWithoutEpisodes))
}

type UpdateSongs struct {
	Data  map[string]any `json:"data"`
	Songs []string       `json:"songs"`
}

func (input *UpdateSongs) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Data, rule.Required),
		rule.Field(&input.Songs, rule.Required, songsExistWithoutEpisodes),
	)
}

// Edit reads a missing track, disc or year as 0. A null album artist is blank, and a missing one
// keeps what each song has.
func (input *UpdateSongs) Edit() library.SongEdit {
	albumArtistName := input.text("album_artist_name")
	if _, sent := input.Data["album_artist_name"]; sent && albumArtistName == nil {
		albumArtistName = new("")
	}

	return library.SongEdit{
		Title:           input.text("title"),
		ArtistName:      input.text("artist_name"),
		AlbumName:       input.text("album_name"),
		AlbumArtistName: albumArtistName,
		Track:           new(values.LooseInt(input.Data["track"])),
		Disc:            new(values.LooseInt(input.Data["disc"])),
		Year:            new(values.LooseInt(input.Data["year"])),
		Genre:           input.text("genre"),
		Lyrics:          input.text("lyrics"),
	}
}

func (input *UpdateSongs) text(key string) *string {
	switch value := input.Data[key].(type) {
	case nil:
		return nil
	case string:
		return &value
	case bool:
		if value {
			return new("1")
		}

		return new("")
	case float64:
		return new(strconv.FormatFloat(value, 'f', -1, 64))
	default:
		return new(fmt.Sprint(value))
	}
}
