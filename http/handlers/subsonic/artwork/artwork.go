// Package artwork serves covers and avatars. Subsonic clients find them by the ID of what they show.
package artwork

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/http/subsonicapi"
	"app/models"
	"app/repositories"
	"app/resources"
	"app/services/images"
	"app/services/subsonic"
)

// Cover belongs to an album, an artist, a podcast or a playlist, tried in that order.
func Cover(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicID](r)
	if err != nil {
		return web.Fail(err)
	}

	cover, err := findCover(r, *r.User[models.User](), input.ID)
	if err != nil {
		return web.Fail(err)
	}

	if cover.URL != "" {
		return web.Redirect(cover.URL)
	}

	exists, err := images.Exists(r, &cover.FileName)
	if err != nil {
		return web.Fail(err)
	}

	if !exists {
		return web.Text(string(resources.DefaultCover)).WithHeader("Content-Type", "image/png")
	}

	return serve(r, cover.FileName)
}

// Avatar is only one that the user uploaded.
func Avatar(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicUsername](r)
	if err != nil {
		return web.Fail(err)
	}

	organizationID := r.User[models.User]().OrganizationID
	user, err := repositories.FindUserByEmailInOrganization(r, input.Username, organizationID)
	if err != nil {
		return web.Fail(err)
	}

	if user == nil {
		return web.Fail(subsonic.ErrNotFound)
	}

	if user.AvatarFile == nil || *user.AvatarFile == "" {
		return web.Fail(subsonic.NotFound("Avatar not set."))
	}

	exists, err := images.Exists(r, user.AvatarFile)
	if err != nil {
		return web.Fail(err)
	}

	if !exists {
		return web.Fail(subsonic.NotFound("Avatar file not found."))
	}

	return serve(r, *user.AvatarFile)
}

// serve lets a client keep the image, which gets a new name when it changes.
func serve(r *web.Request, fileName string) *web.Response {
	return web.DiskFile(images.Location(r, fileName)).WithHeader("ETag", `"`+fileName+`"`)
}
