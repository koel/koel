package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type UpdateQueueState struct {
	Songs []string `json:"songs"`
}

func (input *UpdateQueueState) Rules(r *web.Request) (validation.Rules, error) {
	viewer, err := viewerOf(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(input, rule.Field(&input.Songs, rule.Present, songsAccessibleTo(viewer))), nil
}

type UpdatePlaybackStatus struct {
	Song     string `json:"song"`
	Position *int64 `json:"position"`
}

func (input *UpdatePlaybackStatus) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Song, rule.Required, rule.Exists("songs", "id")),
		rule.Field(&input.Position, rule.Required),
	)
}
