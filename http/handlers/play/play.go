package play

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/services"
	"app/services/streaming"
	"app/values"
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

	if source.IsRedirect() {
		return web.Redirect(source.RedirectURL)
	}

	response := web.File(source.Path)
	if contentType := contentTypeOf(source, song); contentType != "" {
		response.WithHeader("Content-Type", contentType)
	}

	return response
}

// contentTypeOf names the type Go may not know from the extension: the song's own, or AAC in MP4 for a transcode.
func contentTypeOf(source values.StreamSource, song models.Song) string {
	if source.Path != song.Path {
		return "audio/mp4"
	}

	if song.MimeType == nil {
		return ""
	}

	return *song.MimeType
}
