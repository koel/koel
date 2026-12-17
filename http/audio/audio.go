// Package audio answers with the audio of songs and episodes, and ends live streams when the server stops.
package audio

import (
	"os"
	"strings"

	"go.laravel.com/web"

	"app/models"
	"app/values"
)

func Response(source values.AudioSource, song models.Song) *web.Response {
	if source.IsRedirect() {
		return web.Redirect(source.RedirectURL)
	}

	response := inlineFile(source.Path)
	if contentType := contentTypeOf(source, song); contentType != "" {
		response.WithHeader("Content-Type", contentType)
	}

	return response
}

// Attachment is for clients that keep the file.
func Attachment(r *web.Request, source values.AudioSource) *web.Response {
	if source.IsRedirect() {
		return web.Redirect(source.RedirectURL)
	}

	if source.IsTemporary {
		r.AfterResponse(func() { _ = os.Remove(source.Path) })
	}

	return web.Download(source.Path, source.FileName)
}

// inlineFile names the file, which web.File doesn't.
func inlineFile(path string) *web.Response {
	response := web.Download(path, "")
	disposition := strings.Replace(response.Header.Get("Content-Disposition"), "attachment", "inline", 1)

	return response.WithHeader("Content-Disposition", disposition)
}

// contentTypeOf names the type Go may not know from the extension: the song's own, or M4A for a transcode.
func contentTypeOf(source values.AudioSource, song models.Song) string {
	if song.IsEpisode() {
		return "audio/mpeg"
	}

	if source.IsTranscode {
		return "audio/m4a"
	}

	if song.MimeType == nil {
		return ""
	}

	return *song.MimeType
}
