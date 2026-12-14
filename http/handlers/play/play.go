package play

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/audio"
	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/services"
	"app/services/streaming"
)

// Show plays the song, transcoded at the user's chosen quality when the path asks for a transcode.
func Show(r *web.Request) *web.Response {
	song, err := repositories.FindSong(r, r.PathValue("song"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.StreamSong(&song)); err != nil {
		return web.Fail(err)
	}

	options, err := r.Query[requests.PlayOptions]()
	if err != nil {
		return web.Fail(err)
	}

	request := streaming.Request{ClientLosslessFormats: options.Lossless}
	if transcode, _ := strconv.Atoi(r.PathValue("transcode")); transcode != 0 {
		request.Transcodes = true
		request.BitRate = r.User[models.User]().TranscodeQuality(services.From(r).Koel.DefaultTranscodeQuality())
	}

	source, err := streaming.SourceOf(r, song, request)
	if err != nil {
		return web.Fail(err)
	}

	return audio.Response(source, song)
}
