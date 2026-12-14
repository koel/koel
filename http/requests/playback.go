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

// longestBrowserID leaves room for the UUID a browser makes up for itself.
const longestBrowserID = 64

// longestEventName is the length of the column.
const longestEventName = 255

type ListenToEvents struct {
	Browser string `json:"browser"`
}

func (input *ListenToEvents) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Browser, rule.Required, rule.Max(longestBrowserID)))
}

// RelayRemoteCommand is a command of the remote control, whose data only the browsers know.
type RelayRemoteCommand struct {
	Name    string `json:"name"`
	Browser string `json:"browser"`
	Data    any    `json:"data"`
}

func (input *RelayRemoteCommand) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Name, rule.Required, rule.Max(longestEventName), rule.Regex(`\ASOCKET_[A-Z_]+\z`)),
		rule.Field(&input.Browser, rule.Required, rule.Max(longestBrowserID)),
	)
}

// ITunesSong names the song to find, next to the token the guard reads.
type ITunesSong struct {
	Title    string `json:"q"`
	APIToken string `json:"api_token"`
}

func (song *ITunesSong) Rules() validation.Rules {
	return validation.For(song,
		rule.Field(&song.Title, rule.Required),
		rule.Field(&song.APIToken, rule.Required),
	)
}
