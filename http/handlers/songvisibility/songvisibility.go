// Package songvisibility shares the user's songs with their organization, and takes them back.
package songvisibility

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/services/library"
)

func Publicize(r *web.Request) *web.Response {
	songs, err := ownedSongs(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := library.PublicizeSongs(r, songs); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Privatize answers with the IDs of the songs it made private.
func Privatize(r *web.Request) *web.Response {
	songs, err := ownedSongs(r)
	if err != nil {
		return web.Fail(err)
	}

	ids, err := library.PrivatizeSongs(r, songs)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(ids)
}

func ownedSongs(r *web.Request) ([]models.Song, error) {
	input, err := r.Validate[requests.ExistingSongs]()
	if err != nil {
		return nil, err
	}

	songs, err := repositories.GetSongsByIDs(r, input.Songs)
	if err != nil {
		return nil, err
	}

	return songs, auth.Authorize(r, policies.OwnSongs(songs))
}
