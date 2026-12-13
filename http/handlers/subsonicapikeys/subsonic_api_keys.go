package subsonicapikeys

import (
	"go.laravel.com/web"

	"app/http/handlers/profile"
	"app/models"
	"app/services/users"
)

// Store replaces the user's key.
func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if err := users.RegenerateSubsonicAPIKey(r, user); err != nil {
		return web.Fail(err)
	}

	return profile.Respond(r, *user)
}
