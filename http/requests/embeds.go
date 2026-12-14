package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/enums"
	"app/values"
)

type ResolveEmbed struct {
	EmbeddableID   string               `json:"embeddable_id"`
	EmbeddableType enums.EmbeddableType `json:"embeddable_type"`
}

func (input *ResolveEmbed) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.EmbeddableID, rule.When(
			input.EmbeddableType != enums.EmbedFavorites,
			rule.Required.Message("The embeddable id field is required unless embeddable type is in favorites."),
		)),
		rule.Field(&input.EmbeddableType, rule.Required, rule.In(
			enums.EmbedPlayable,
			enums.EmbedPlaylist,
			enums.EmbedAlbum,
			enums.EmbedArtist,
			enums.EmbedFavorites,
		)),
	)
}

// EmbedOptions takes any theme, since a page without one falls back to the default.
type EmbedOptions struct {
	Theme   string            `json:"theme"`
	Layout  enums.EmbedLayout `json:"layout"`
	Preview bool              `json:"preview"`
}

func (input *EmbedOptions) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Theme, rule.Required, rule.Max(32)),
		rule.Field(&input.Layout, rule.Required, rule.In(enums.FullEmbed, enums.CompactEmbed)),
	)
}

func (input *EmbedOptions) Values() values.EmbedOptions {
	return values.EmbedOptions{Theme: input.Theme, Layout: input.Layout, Preview: input.Preview}
}
