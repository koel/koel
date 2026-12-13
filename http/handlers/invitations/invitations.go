package invitations

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/invitations"
	"app/services/users"
)

// Show tells whom an invitation is for.
func Show(r *web.Request) *web.Response {
	input, err := r.Query[requests.InvitationToken]()
	if err != nil {
		return web.Fail(err)
	}

	prospect, err := invitations.FindProspect(r, input.Token)
	if err != nil {
		return web.Fail(err)
	}

	role, err := repositories.GetUserRole(r, prospect)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.UserProspect(prospect, role, resources.GuestView(r)))
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[requests.InviteUsers]()
	if err != nil {
		return web.Fail(err)
	}

	role, err := requests.AssignableRole(r, input.Role)
	if err != nil {
		return web.Fail(err)
	}

	prospects, err := invitations.Invite(r, input.Emails, role, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	shown := make([]resources.UserProspectResource, len(prospects))
	for i, prospect := range prospects {
		shown[i] = resources.UserProspect(prospect, role, resources.GuestView(r))
	}

	return web.JSON(shown)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[requests.RevokeInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	prospect, err := invitations.FindProspectInOrganizationOf(r, *r.User[models.User](), input.Email)
	if err != nil {
		return web.Fail(err)
	}

	if err := users.DeleteRecord(r, prospect); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
