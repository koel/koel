package values

import (
	"cmp"

	"app/enums"
)

const defaultEmbedTheme = "classic"

// EmbedOptions is how an embed looks and plays. The zero values stand for the defaults, which keeps links short.
type EmbedOptions struct {
	Theme   string            `json:"theme,omitzero"`
	Layout  enums.EmbedLayout `json:"layout,omitzero"`
	Preview bool              `json:"preview,omitzero"`
}

// AllowedOn gives up the theme and the preview mode outside of Koel Plus.
func (options EmbedOptions) AllowedOn(isPlus bool) EmbedOptions {
	if isPlus {
		return options
	}

	return EmbedOptions{Layout: options.Layout}
}

func (options EmbedOptions) WithDefaults() EmbedOptions {
	options.Theme = cmp.Or(options.Theme, defaultEmbedTheme)
	options.Layout = cmp.Or(options.Layout, enums.FullEmbed)

	return options
}

func (options EmbedOptions) WithoutDefaults() EmbedOptions {
	if options.Theme == defaultEmbedTheme {
		options.Theme = ""
	}

	if options.Layout == enums.FullEmbed {
		options.Layout = ""
	}

	return options
}
