// Package tagsongs pages through the songs a tag is on.
package tagsongs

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

	options, err := r.Query[requests.ListOptions]()
	if err != nil {
		return web.Fail(err)
	}

	sorts, err := options.ParseSort("songs.title_sort", repositories.ParseSongSorts)
	if err != nil {
		return web.Fail(err)
	}

	direction, err := options.Direction()
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	page, err := repositories.PaginateSongsWithTag(r, view.Viewer, tag, sorts, direction, requests.PageRequestOf(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Page(r, page, resources.Songs(page.Items, view)))
}

// Queue answers with songs of the tag to play.
func Queue(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r, "tag")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.OwnTag(&tag)); err != nil {
		return web.Fail(err)
	}

	options, err := r.Query[requests.QueueRandomly]()
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetSongsWithTagToQueue(r, view.Viewer, tag, options.Limit, options.Random)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Songs(songs, view))
}
