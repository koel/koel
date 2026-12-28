// Package sharedtags lists the user's tags that every one of several items has.
package sharedtags

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/repositories"
	"app/resources"
)

func Index(r *web.Request) *web.Response {
	input, err := r.Validate[requests.Taggables]()
	if err != nil {
		return web.Fail(err)
	}

	found, err := repositories.GetTagsSharedByTaggables(r, *r.User[models.User](), input.Type, input.IDs)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Tags(found))
}
