package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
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

	var apiKey string
	if input.APIKey != nil {
		apiKey = *input.APIKey
	}

	organizationID := r.User[models.User]().OrganizationID
	if err := settings.UpdateYouTubeAPIKey(r, organizationID, apiKey); err != nil {
		return web.Fail(err)
	}

	youTube, err := settings.YouTubeOf(r, organizationID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(youTube)
}
