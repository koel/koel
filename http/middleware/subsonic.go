package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/rest"
	"app/models"
	"app/services/subsonic"
)

// SubsonicClients lets a client in with the credentials it sends along with every request.
var SubsonicClients = auth.Via(func(r *web.Request) (*models.User, error) {
	return subsonic.Authenticate(r, rest.CredentialsOf(r), r.IP())
})
