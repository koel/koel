// Package demosessions gives each visitor of the demo an account.
package demosessions

import (
	"net/http"

	"go.laravel.com/web"

	"app/services"
	"app/services/users"
)

type account struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Create leaves the account in the session, for the app to log in with.
func Create(r *web.Request) *web.Response {
	if !services.From(r).Koel.IsDemo {
		return web.Abort(http.StatusForbidden)
	}

	user, err := users.FindOrCreateDemoUser(r, r.IP(), r.UserAgent())
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/").With("demo_account", account{Email: user.Email, Password: users.DemoPassword})
}
