// Package information tells what an encyclopedia knows about an album or an artist.
package information

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/http/subsonicapi"
	"app/jobs"
	"app/models"
	"app/repositories"
	"app/resources"
	"app/resources/opensubsonic"
	"app/services/viewers"
)

func Album(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicID](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	album, err := repositories.GetAlbumForViewer(r, viewer, input.ID)
	if err != nil {
		return web.Fail(err)
	}

	information, err := jobs.LookUpAlbum(r, &album)
	if err != nil {
		return web.Fail(err)
	}

	if information == nil {
		return subsonicapi.Answer(r, "albumInfo", opensubsonic.AlbumInfo{})
	}

	return subsonicapi.Answer(r, "albumInfo", opensubsonic.AlbumInfoOf(resources.WithStoredCover(r, album, *information)))
}

func Artist(r *web.Request) *web.Response {
	return answerWithArtist(r, "artistInfo2")
}

// FolderArtist is for clients that browse by folder.
func FolderArtist(r *web.Request) *web.Response {
	return answerWithArtist(r, "artistInfo")
}

func answerWithArtist(r *web.Request, name string) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicID](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	found, err := repositories.GetArtistForViewer(r, viewer, input.ID)
	if err != nil {
		return web.Fail(err)
	}
	artist := found.Artist

	information, err := jobs.LookUpArtist(r, &artist)
	if err != nil {
		return web.Fail(err)
	}

	if information == nil {
		return subsonicapi.Answer(r, name, opensubsonic.ArtistInfo{})
	}

	return subsonicapi.Answer(r, name, opensubsonic.ArtistInfoOf(resources.WithStoredImage(r, artist, *information)))
}
