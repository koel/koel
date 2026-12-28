// Package taggeditems lists the songs, albums and artists a tag is on.
package taggeditems

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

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

	songs, err := repositories.GetSongsWithTag(r, view.Viewer, tag)
	if err != nil {
		return web.Fail(err)
	}

	albums, err := repositories.GetAlbumsWithTag(r, view.Viewer, tag)
	if err != nil {
		return web.Fail(err)
	}

	artists, err := repositories.GetArtistsWithTag(r, view.Viewer, tag)
	if err != nil {
		return web.Fail(err)
	}

	data, err := resources.TaggedItems(songs, albums, artists, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}
