// Package embedoptions encrypts how an embed looks and plays, for its link to carry.
package embedoptions

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/resources"
	"app/services"
	"app/services/embeds"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.EmbedOptions]()
	if err != nil {
		return web.Fail(err)
	}

	isPlus, err := services.IsPlus(r)
	if err != nil {
		return web.Fail(err)
	}

	encrypted, err := embeds.EncryptOptions(r, input.Values().AllowedOn(isPlus))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.EncryptedEmbedOptionsResource{Encrypted: encrypted})
}
