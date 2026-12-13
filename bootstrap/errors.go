package bootstrap

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// renderUnauthenticated sends an app asking for JSON a 401 with an error, and a browser to the home page, which
// shows the login form. Subsonic clients get their own answers.
func renderUnauthenticated(r *web.Request, err error) *web.Response {
	if !errors.Is(err, auth.ErrUnauthenticated) || strings.HasPrefix(r.URL.Path, "/rest/") {
		return nil
	}

	if asksForJSON(r) {
		return web.JSON(map[string]string{"error": "Unauthenticated."}).WithStatus(http.StatusUnauthorized)
	}

	return web.Redirect("/")
}

// asksForJSON is unlike ExpectsJSON in that an API route alone doesn't ask, so a browser opening an API URL is still
// sent home.
func asksForJSON(r *web.Request) bool {
	accepted := strings.TrimSpace(strings.Split(r.Header.Get("Accept"), ",")[0])
	acceptsAnything := accepted == "" || accepted == "*/*" || accepted == "*"

	return r.WantsJSON() || r.IsAJAX() && acceptsAnything
}
