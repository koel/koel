// Package embedstreams plays songs in embeds, to visitors with a signed link from the embed.
package embedstreams

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/audio"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/services/embeds"
	"app/services/streamsources"
	"app/services/transcoding"
	"app/services/viewers"
	"app/values"
)

func Show(r *web.Request) *web.Response {
	embed, err := repositories.GetEmbedWithOwner(r, r.PathValue("embed"))
	if err != nil {
		return web.Fail(err)
	}

	owner, err := viewers.Of(r, *embed.User)
	if err != nil {
		return web.Fail(err)
	}

	if _, err := embeds.FindOf(r, embed, owner, policies.Embed); err != nil {
		return web.Fail(err)
	}

	song, err := repositories.FindSong(r, r.PathValue("song"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.AuthorizeFor(r, embed.User, policies.AccessSong(&song)); err != nil {
		return web.Fail(err)
	}

	source, err := sourceOf(r, song, owner.IsPlus)
	if err != nil {
		return web.Fail(err)
	}

	return audio.Response(source, song)
}

func sourceOf(r *web.Request, song models.Song, isPlus bool) (values.StreamSource, error) {
	options, err := embeds.DecryptOptions(r, r.PathValue("options"), isPlus)
	if err != nil {
		return values.StreamSource{}, err
	}

	if options.Preview {
		preview, err := repositories.FindTranscode(r, song.ID, transcoding.PreviewBitRate, true)
		if err != nil {
			return values.StreamSource{}, err
		}

		if preview != nil {
			return transcoding.PreviewLocation(r, song, "")
		}
	}

	return streamsources.Of(r, song, streamsources.Request{})
}
