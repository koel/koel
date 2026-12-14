package users

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/users"
)

// Index lists everyone in the viewer's organization.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	members, err := repositories.GetUsersInOrganization(r, r.User[models.User]().OrganizationID)
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	shown, err := resources.Users(r, members, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(shown)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[requests.StoreUser]()
	if err != nil {
		return web.Fail(err)
	}

	role, err := requests.AssignableRole(r, input.Role)
	if err != nil {
		return web.Fail(err)
	}

	user, err := users.Create(r, input.Details(role), r.User[models.User]().OrganizationID)
	if err != nil {
		return web.Fail(err)
	}

	shown, err := show(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(shown)
}

func Update(r *web.Request) *web.Response {
	user, err := managedUser(r, policies.UpdateUser)
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[requests.UpdateUser]()
	if err != nil {
		return web.Fail(err)
	}

	role, err := requests.AssignableRole(r, input.Role)
	if err != nil {
		return web.Fail(err)
	}

	if err := users.Update(r, &user, input.Details(role)); err != nil {
		return web.Fail(err)
	}

	shown, err := show(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(shown)
}

// Destroy signs the user out now and deletes them in the background.
func Destroy(r *web.Request) *web.Response {
	user, err := managedUser(r, policies.DestroyUser)
	if err != nil {
		return web.Fail(err)
	}

	if err := users.RequestDeletion(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func managedUser(r *web.Request, ability func(*models.User) auth.Ability[models.User]) (models.User, error) {
	user, err := model.FromRouteBy[models.User](r, "user", "public_id")
	if err != nil {
		return user, err
	}

	return user, auth.Authorize(r, ability(&user))
}

func show(r *web.Request, user models.User) (resources.UserResource, error) {
	if err := model.Load(r, &user, "roles"); err != nil {
		return resources.UserResource{}, err
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return resources.UserResource{}, err
	}

	shown, err := resources.Users(r, []models.User{user}, view)
	if err != nil {
		return resources.UserResource{}, err
	}

	return shown[0], nil
}
