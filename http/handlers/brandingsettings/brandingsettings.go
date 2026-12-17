package brandingsettings

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/services/settings"
)

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UpdateBranding]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateSettings()); err != nil {
		return web.Fail(err)
	}

	if err := settings.UpdateBranding(r, r.User[models.User]().OrganizationID, input.Branding()); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
