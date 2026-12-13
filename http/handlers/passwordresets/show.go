package passwordresets

import (
	"encoding/base64"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/services"
)

// Show sends a reset link the framework built to Koel's own reset form.
func Show(r *web.Request) *web.Response {
	payload := base64.StdEncoding.EncodeToString([]byte(r.URL.Query().Get("email") + "|" + r.PathValue("token")))

	return web.Redirect(services.From(r).Koel.ClientURL(config.From(r).App.URL, "reset-password/"+payload))
}
