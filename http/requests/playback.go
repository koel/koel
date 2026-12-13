package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/enums"
)

// PlayOptions names the lossless formats the player plays without transcoding.
type PlayOptions struct {
	Lossless []enums.LosslessFormat `json:"lossless"`
}

type PlayURLOptions struct {
	Transcode bool                   `json:"transcode"`
	Lossless  []enums.LosslessFormat `json:"lossless"`
}

func (options *PlayOptions) Rules() validation.Rules {
	return validation.For(options, rule.Field(&options.Lossless, knownLosslessFormats))
}

func (options *PlayURLOptions) Rules() validation.Rules {
	return validation.For(options, rule.Field(&options.Lossless, knownLosslessFormats))
}

var knownLosslessFormats = rule.Each(rule.In(enums.FLAC, enums.ALAC, enums.WAV, enums.AIFF))

// DownloadSongs takes exactly one song.
type DownloadSongs struct {
	Songs []string `json:"songs"`
}

func (input *DownloadSongs) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Songs, rule.Required, rule.Size(1)))
}
