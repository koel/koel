package tags

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/tags"
)

func Index(r *web.Request) *web.Response {
	found, err := repositories.GetTagsOfUser(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Tags(found))
}

func Show(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r, "tag")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.OwnTag(&tag)); err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	summary, err := repositories.GetTaggedSongsSummary(r, view.Viewer, tag)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.TagWithSongsSummary(tag, summary))
}

func Update(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r, "tag")
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[requests.UpdateTag]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.OwnTag(&tag)); err != nil {
		return web.Fail(err)
	}

	renamed, err := tags.Rename(r, tag, input.Name)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Tag(renamed))
}

func Destroy(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r, "tag")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.OwnTag(&tag)); err != nil {
		return web.Fail(err)
	}

	if err := tags.Delete(r, tag); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
