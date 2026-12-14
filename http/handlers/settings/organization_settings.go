package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/resources"
	"app/services/settings"
)

func UpdateBranding(r *web.Request) *web.Response {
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

func UpdateYouTube(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UpdateYouTubeSettings]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateSettings()); err != nil {
		return web.Fail(err)
	}

	organizationID := r.User[models.User]().OrganizationID
	if err := settings.UpdateYouTubeAPIKey(r, organizationID, textOf(input.APIKey)); err != nil {
		return web.Fail(err)
	}

	youTube, err := settings.YouTubeOf(r, organizationID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(youTube)
}

func UpdateAI(r *web.Request) *web.Response {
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
		APIKey:   textOf(input.APIKey),
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.AISettings(ai))
}

func textOf(text *string) string {
	if text == nil {
		return ""
	}

	return *text
}
