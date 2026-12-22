package middleware

import (
	"go.laravel.com/web"

	"app/http/subsonicapi"
	"app/models"
	"app/services/subsonic"
)

// SubsonicClients lets a client in with the credentials it sends along with every request.
var SubsonicClients = identifyUser(func(r *web.Request) (*models.User, error) {
	return subsonic.Authenticate(r, subsonicapi.CredentialsOf(r), r.IPNetwork())
})
