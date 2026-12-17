// Package media sends the audio of songs and episodes, whole or in the ranges a client asks for.
package media

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/audio"
	"app/http/requests"
	"app/http/subsonicapi"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/services"
	"app/services/streamsources"
	"app/services/subsonic"
)

// Stream transcodes when the client names a maximum bit rate, unless it wants the original file.
func Stream(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicStream](r)
	if err != nil {
		return web.Fail(err)
	}

	song, err := getSong(r, input.ID)
	if err != nil {
		return web.Fail(err)
	}

	wantsOriginal := input.Format == "raw"
	source, err := streamsources.Of(r, song, streamsources.Request{
		Transcodes:  input.MaxBitRate > 0 && !wantsOriginal,
		BitRate:     input.MaxBitRate,
		StreamsFile: wantsOriginal,
	})
	if err != nil {
		return web.Fail(err)
	}

	return audio.Response(source, song)
}

func Download(r *web.Request) *web.Response {
	if !services.From(r).Koel.AllowsDownload {
		return web.Fail(subsonic.ErrNotAuthorized)
	}

	input, err := subsonicapi.Input[requests.SubsonicID](r)
	if err != nil {
		return web.Fail(err)
	}

	song, err := getSong(r, input.ID)
	if err != nil {
		return web.Fail(err)
	}

	source, err := streamsources.OfDownload(r, song)
	if err != nil {
		return web.Fail(err)
	}

	if source == nil {
		return web.Fail(subsonic.ErrNotFound)
	}

	return audio.Attachment(r, *source)
}

func getSong(r *web.Request, id string) (models.Song, error) {
	song, err := repositories.FindSong(r, id)
	if err != nil {
		return song, err
	}

	return song, auth.Authorize(r, policies.AccessSong(&song))
}
