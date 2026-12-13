package config

import (
	"cmp"
	"os/exec"
	"slices"
	"time"

	"go.laravel.com/config"
)

type Streaming struct {
	TranscodeBitRate      int
	OutputBitRate         int
	AACFast               bool
	FFmpeg                string
	TranscodesFLAC        bool
	TranscodeTimeout      time.Duration
	TranscodesOnScan      bool
	CreatesPreviewsOnScan bool
}

func StreamingFromEnv(env *config.Env) Streaming {
	return Streaming{
		TranscodeBitRate:      env.Int("TRANSCODE_BIT_RATE", 0),
		OutputBitRate:         env.Int("OUTPUT_BIT_RATE", 128),
		AACFast:               env.Bool("TRANSCODE_AAC_FAST", true),
		FFmpeg:                env.String("FFMPEG_PATH", ""),
		TranscodesFLAC:        env.Bool("TRANSCODE_FLAC", true),
		TranscodeTimeout:      time.Duration(env.Int("TRANSCODE_TIMEOUT", 300)) * time.Second,
		TranscodesOnScan:      env.Bool("TRANSCODE_ON_SCAN", false),
		CreatesPreviewsOnScan: env.Bool("PREVIEWS_ON_SCAN", false),
	}
}

func (streaming Streaming) BitRate() int {
	if streaming.TranscodeBitRate > 0 {
		return streaming.TranscodeBitRate
	}

	return streaming.OutputBitRate
}

// FFmpegPath finds ffmpeg, or returns "" when it isn't installed.
func (streaming Streaming) FFmpegPath() string {
	path, err := exec.LookPath(cmp.Or(streaming.FFmpeg, "ffmpeg"))
	if err != nil {
		return ""
	}

	return path
}

// MimeTypeNeedsTranscoding reports whether browsers can't play a file of the type as it is.
func (streaming Streaming) MimeTypeNeedsTranscoding(mimeType string) bool {
	if streaming.TranscodesFLAC && (mimeType == "audio/flac" || mimeType == "audio/x-flac") {
		return true
	}

	return slices.Contains(TranscodeRequiredMimeTypes, mimeType)
}

var TranscodeRequiredMimeTypes = []string{
	"audio/vorbis",
	"audio/x-flac",
	"audio/amr",
	"audio/ac3",
	"audio/dts",
	"audio/vnd.rn-realaudio",
	"audio/x-ms-wma",
	"video/x-ms-asf",
	"audio/basic",
	"audio/vnd.wave",
	"audio/aiff",
	"audio/x-aiff",
	"audio/x-m4a",
	"audio/x-matroska",
	"audio/x-ape",
	"audio/tta",
	"audio/x-wavpack",
	"audio/x-optimfrog",
	"audio/x-shorten",
	"audio/x-lpac",
	"audio/x-dsd",
	"audio/x-speex",
	"audio/x-dss",
	"audio/x-audible",
	"audio/x-twinvq",
	"audio/vqf",
	"audio/x-musepack",
	"audio/x-monkeys-audio",
	"audio/x-voc",
}

var AcceptedAudioExtensions = []string{
	"mp3", "mp4", "m4a", "aac", "ogg", "opus", "flac", "fla", "amr", "ac3", "dts", "ra", "rm", "wma", "au", "wav",
	"aif", "aiff", "aifc", "mka", "webm", "ape", "tta", "wv", "wvc", "ofr", "ofs", "shn", "lpac", "dsf", "dff", "spx",
	"dss", "aa", "vqf", "mpc", "mp+", "voc",
}
