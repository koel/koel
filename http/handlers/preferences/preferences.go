package preferences

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/services/users"
)

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UpdatePreference]()
	if err != nil {
		return web.Fail(err)
	}

	if err := users.SavePreference(r, *r.User[models.User](), input.Key, input.Value); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
