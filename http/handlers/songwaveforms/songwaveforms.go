package songwaveforms

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
)

// Show finds no waveform for a song Koel Plus hasn't analyzed yet.
func Show(r *web.Request) *web.Response {
	song, err := model.FromRoute[models.Song](r, "song")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.StreamSong(&song)); err != nil {
		return web.Fail(err)
	}

	waveform, err := repositories.FindWaveform(r, song)
	if err != nil {
		return web.Fail(err)
	}

	if waveform == nil {
		return web.JSON(map[string]string{"message": ""}).WithStatus(http.StatusNotFound)
	}

	return web.JSON(resources.WaveformResource{Waveform: waveform})
}
