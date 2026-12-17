package users

import (
	"go.laravel.com/web"

	"app/enums"
	"app/http/requests"
	"app/http/subsonicapi"
	"app/models"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/subsonic"
)

// Show lets anyone look themselves up, and who manages users also the others in the organization.
func Show(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicUsername](r)
	if err != nil {
		return web.Fail(err)
	}

	user := *r.User[models.User]()
	if input.Username != user.Email {
		found, err := findManagedUser(r, user, input.Username)
		if err != nil {
			return web.Fail(err)
		}
		user = found
	}

	role, err := repositories.GetUserRole(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.Answer(r, "user", opensubsonic.UserOf(user, role))
}

func findManagedUser(r *web.Request, manager models.User, email string) (models.User, error) {
	managesUsers, err := repositories.UserHasPermission(r, manager, enums.ManageUsers)
	if err != nil {
		return models.User{}, err
	}

	if !managesUsers {
		return models.User{}, subsonic.ErrNotAuthorized
	}

	user, err := repositories.FindUserByEmailInOrganization(r, email, manager.OrganizationID)
	if err != nil {
		return models.User{}, err
	}

	if user == nil {
		return models.User{}, subsonic.ErrNotFound
	}

	return *user, nil
}
