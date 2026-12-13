// Package profile lets users see and change their own account.
package profile

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/resources"
	"app/services/users"
)

func Show(r *web.Request) *web.Response {
	return Respond(r, *r.User[models.User]())
}

// Respond shows the logged-in user with changes the request made to them, which r.User doesn't have.
func Respond(r *web.Request, user models.User) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	shown, err := resources.CurrentUser(r, user, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(shown)
}

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if err := users.UpdateOwnProfile(r, user, input.Details()); err != nil {
		return web.Fail(err)
	}

	return Respond(r, *user)
}
