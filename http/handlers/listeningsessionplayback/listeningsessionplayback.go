// Package listeningsessionplayback has any member play, pause, seek and skip for everyone in a Listen Together session.
package listeningsessionplayback

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/resources"
	"app/services/listeningsessions"
)

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UpdateListeningSessionPlayback]()
	if err != nil {
		return web.Fail(err)
	}

	version, err := listeningsessions.UpdatePlayback(r, r.PathValue("token"), *r.User[models.User](), input.Playback())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.ListeningSessionVersionResource{Version: version})
}

func EndSong(r *web.Request) *web.Response {
	input, err := r.Validate[requests.EndListeningSessionSong]()
	if err != nil {
		return web.Fail(err)
	}

	songEnd := listeningsessions.SongEnd{SongID: input.Song, PlayedLength: input.PlayedLength}
	version, err := listeningsessions.EndSong(r, r.PathValue("token"), *r.User[models.User](), songEnd)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.ListeningSessionVersionResource{Version: version})
}
