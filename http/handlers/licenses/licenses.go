package licenses

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/policies"
	"app/services"
)

func Activate(r *web.Request) *web.Response {
	input, err := r.Validate[requests.ActivateLicense]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ActivateLicense()); err != nil {
		return web.Fail(err)
	}

	if _, err := services.From(r).License.Activate(r, input.Key); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
