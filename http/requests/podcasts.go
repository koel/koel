package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type PodcastFilters struct {
	FavoritesOnly bool `json:"favorites_only"`
}

type StorePodcast struct {
	URL string `json:"url"`
}

func (input *StorePodcast) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.URL, rule.Bail, rule.Required, rule.URL, publicURL))
}

type EpisodeOptions struct {
	Refresh bool `json:"refresh"`
}
