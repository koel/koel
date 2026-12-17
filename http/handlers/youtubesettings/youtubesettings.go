package youtubesettings

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/services/settings"
	"app/support"
)

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UpdateYouTubeSettings]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateSettings()); err != nil {
		return web.Fail(err)
	}

	organizationID := r.User[models.User]().OrganizationID
	if err := settings.UpdateYouTubeAPIKey(r, organizationID, support.ValueOf(input.APIKey)); err != nil {
		return web.Fail(err)
	}

	youTube, err := settings.YouTubeOf(r, organizationID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(youTube)
}
