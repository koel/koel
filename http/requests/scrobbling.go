package requests

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/services/listenbrainz"
)

type Scrobble struct {
	Timestamp *int64 `json:"timestamp"`
}

func (input *Scrobble) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Timestamp, rule.Required))
}

type LastFMSessionKey struct {
	Key string `json:"key"`
}

func (input *LastFMSessionKey) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Key, rule.Required))
}

type LastFMCallback struct {
	Token string `json:"token"`
	State string `json:"state"`
}

func (input *LastFMCallback) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Token, rule.Required),
		rule.Field(&input.State, rule.Required),
	)
}

type ListenBrainzToken struct {
	Token string `json:"token"`
}

func (input *ListenBrainzToken) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Token, rule.Bail, rule.Required, workingListenBrainzToken))
}

var workingListenBrainzToken = rule.Func(func(ctx context.Context, field validation.Field) error {
	if !listenbrainz.IsValidToken(ctx, field.String()) {
		return field.Fail("Invalid ListenBrainz token.")
	}

	return nil
})
