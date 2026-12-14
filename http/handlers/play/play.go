package play

import (
	"strconv"
	"strings"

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

	return Audio(source, song)
}

// Audio answers with the song's audio from the source.
func Audio(source values.StreamSource, song models.Song) *web.Response {
	if source.IsRedirect() {
		return web.Redirect(source.RedirectURL)
	}

	response := inlineFile(source.Path)
	if contentType := contentTypeOf(source, song); contentType != "" {
		response.WithHeader("Content-Type", contentType)
	}

	return response
}

// inlineFile names the file, which web.File doesn't.
func inlineFile(path string) *web.Response {
	response := web.Download(path, "")
	disposition := strings.Replace(response.Header.Get("Content-Disposition"), "attachment", "inline", 1)

	return response.WithHeader("Content-Disposition", disposition)
}

// contentTypeOf names the type Go may not know from the extension: the song's own, or M4A for a transcode.
func contentTypeOf(source values.StreamSource, song models.Song) string {
	if song.IsEpisode() {
		return "audio/mpeg"
	}

	if source.Path != song.Path {
		return "audio/m4a"
	}

	if song.MimeType == nil {
		return ""
	}

	return *song.MimeType
}
