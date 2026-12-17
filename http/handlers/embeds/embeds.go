// Package embeds gives an embed's page on another site what it plays.
package embeds

import (
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/embeds"
)

func Show(r *web.Request) *web.Response {
	embed, err := repositories.GetEmbedWithOwner(r, r.PathValue("embed"))
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOfOwner(r, *embed.User)
	if err != nil {
		return web.Fail(err)
	}

	embeddable, err := embeds.FindOf(r, embed, view.Viewer, policies.Embed)
	if err != nil {
		return web.Fail(err)
	}

	playables, err := embeds.PlayablesOf(r, embeddable, view.Viewer)
	if err != nil {
		return web.Fail(err)
	}

	payload, err := payloadOf(r, embed, embeddable, playables, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(payload)
}

func payloadOf(r *web.Request, embed models.Embed, embeddable embeds.Embeddable, playables []models.Song, view resources.View) (resources.EmbedPayloadResource, error) {
	encryptedOptions := r.PathValue("options")

	streamURLs, err := embeds.StreamURLsOf(r, embed, embeddable, playables, encryptedOptions)
	if err != nil {
		return resources.EmbedPayloadResource{}, err
	}

	options, err := embeds.DecryptOptions(r, encryptedOptions, view.Viewer.IsPlus)
	if err != nil {
		return resources.EmbedPayloadResource{}, err
	}

	payload := resources.EmbedPayloadResource{
		Embed:   resources.Embedded(embed, embeddable, playables, streamURLs, view),
		Options: resources.EmbedOptions(options),
	}
	if !view.Viewer.IsPlus {
		return payload, nil
	}

	theme, err := repositories.FindThemeOfUser(r, view.Viewer.User, options.Theme)
	if theme != nil {
		payload.Theme = new(resources.Theme(*theme, view))
	}

	return payload, err
}
