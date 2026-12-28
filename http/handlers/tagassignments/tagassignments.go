// Package tagassignments puts tags on several items of one type at once and takes them off.
package tagassignments

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/tags"
)

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UpdateTagAssignments]()
	if err != nil {
		return web.Fail(err)
	}

	ids, err := repositories.GetIDsOfTaggables(r, input.Type, input.IDs)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AccessTaggables(input.Type, ids)); err != nil {
		return web.Fail(err)
	}

	user := *r.User[models.User]()
	if err := tags.UpdateAssignments(r, user, input.Type, ids, input.Add, input.Remove); err != nil {
		return web.Fail(err)
	}

	found, err := repositories.GetTagsOfUser(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Tags(found))
}
