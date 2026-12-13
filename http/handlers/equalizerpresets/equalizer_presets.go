package equalizerpresets

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/services/users"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.StoreEqualizerPreset]()
	if err != nil {
		return web.Fail(err)
	}

	preset, err := users.AddEqualizerPreset(r, *r.User[models.User](), input.Preset())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(preset)
}

func Destroy(r *web.Request) *web.Response {
	if err := users.RemoveEqualizerPreset(r, *r.User[models.User](), r.PathValue("preset")); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
