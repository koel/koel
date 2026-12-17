package aisettings

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/resources"
	"app/services/settings"
	"app/support"
)

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UpdateAISettings]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateSettings()); err != nil {
		return web.Fail(err)
	}

	ai, err := settings.UpdateAI(r, r.User[models.User]().OrganizationID, settings.AI{
		Enabled:  *input.Enabled,
		Provider: input.Provider,
		APIKey:   support.ValueOf(input.APIKey),
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.AISettings(ai))
}
