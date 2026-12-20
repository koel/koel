package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/services/listeningsessions"
)

type JoinListeningSession struct {
	Code string `json:"code"`
}

func (input *JoinListeningSession) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Code, rule.Required))
}

type StartListeningSession struct {
	Songs       []string `json:"songs"`
	CurrentSong string   `json:"current_song"`
	Position    *float64 `json:"position"`
	IsPlaying   *bool    `json:"is_playing"`
}

func (input *StartListeningSession) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Songs, rule.Present),
		rule.Field(&input.CurrentSong, rule.Required),
		rule.Field(&input.Position, rule.Required, rule.Min(0)),
		rule.Field(&input.IsPlaying, rule.Required),
	)
}

func (input *StartListeningSession) Playback() listeningsessions.Playback {
	return listeningsessions.Playback{
		SongID:    input.CurrentSong,
		Position:  *input.Position,
		IsPlaying: *input.IsPlaying,
	}
}

type UpdateListeningSessionPlayback struct {
	Song      string   `json:"song"`
	Position  *float64 `json:"position"`
	IsPlaying *bool    `json:"is_playing"`
	FromSong  *string  `json:"from_song"`
}

func (input *UpdateListeningSessionPlayback) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Song, rule.Required),
		rule.Field(&input.Position, rule.Required, rule.Min(0)),
		rule.Field(&input.IsPlaying, rule.Required),
	)
}

func (input *UpdateListeningSessionPlayback) Playback() listeningsessions.Playback {
	return listeningsessions.Playback{
		SongID:     input.Song,
		Position:   *input.Position,
		IsPlaying:  *input.IsPlaying,
		FromSongID: input.FromSong,
	}
}

type UpdateListeningSessionSongs struct {
	Songs []string `json:"songs"`
}

func (input *UpdateListeningSessionSongs) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Songs, rule.Present))
}

type EndListeningSessionSong struct {
	Song         string   `json:"song"`
	PlayedLength *float64 `json:"played_length"`
}

func (input *EndListeningSessionSong) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Song, rule.Required),
		rule.Field(&input.PlayedLength, rule.Min(0)),
	)
}
