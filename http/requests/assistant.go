package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type AskAssistant struct {
	Prompt                string  `json:"prompt"`
	CurrentSongID         *string `json:"current_song_id"`
	CurrentRadioStationID *string `json:"current_radio_station_id"`
	ConversationID        *string `json:"conversation_id"`
}

func (input *AskAssistant) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Prompt, rule.Required, rule.Max(500)))
}
