// Package embedresolutions gives users their embed of something, made the first time they ask for it.
package embedresolutions

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/policies"
	"app/resources"
	"app/services/embeds"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.ResolveEmbed]()
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	embeddable, err := embeds.Find(r, view.Viewer, input.EmbeddableType, input.EmbeddableID)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.Embed(embeddable)); err != nil {
		return web.Fail(err)
	}

	embed, isNew, err := embeds.FindOrCreate(r, view.Viewer.User, embeddable)
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resources.Embed(embed, embeddable, view)
	if err != nil {
		return web.Fail(err)
	}

	if isNew {
		return web.Created(resource)
	}

	return web.JSON(resource)
}
