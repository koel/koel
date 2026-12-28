package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/enums"
)

var taggableType = rule.In(enums.TaggablePlayable, enums.TaggableAlbum, enums.TaggableArtist, enums.TaggablePodcast, enums.TaggableRadioStation)

type Taggables struct {
	Type enums.TaggableType `json:"type"`
	IDs  []string           `json:"ids"`
}

func (input *Taggables) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Type, rule.Required, taggableType),
		rule.Field(&input.IDs, rule.Required),
	)
}

type UpdateTagAssignments struct {
	Taggables
	Add    []string `json:"add"`
	Remove []string `json:"remove"`
}

func (input *UpdateTagAssignments) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Type, rule.Required, taggableType),
		rule.Field(&input.IDs, rule.Required),
		rule.Field(&input.Add, rule.Each(rule.Max(255))),
	)
}

type UpdateTag struct {
	Name string `json:"name"`
}

func (input *UpdateTag) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Name, rule.Required, rule.Max(255)))
}
