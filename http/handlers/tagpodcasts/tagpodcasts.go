// Package tagpodcasts pages through the podcasts a tag is on.
package tagpodcasts

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
)

func Index(r *web.Request) *web.Response {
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

	page, err := repositories.PaginatePodcastsWithTag(r, view.Viewer, tag, requests.PageRequestOf(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Page(r, page, resources.Podcasts(page.Items)))
}
