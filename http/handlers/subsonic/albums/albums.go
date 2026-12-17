package albums

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/http/subsonicapi"
	"app/models"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/viewers"
)

func Show(r *web.Request) *web.Response {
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

	songs, err := repositories.GetSongsOnAlbum(r, viewer, album)
	if err != nil {
		return web.Fail(err)
	}

	listening, err := repositories.GetAlbumListening(r, viewer, []models.Album{album})
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.Answer(r, "album", opensubsonic.AlbumWithSongs{
		AlbumID3: opensubsonic.AlbumID3Of(album, listening[album.ID]),
		Songs:    opensubsonic.MapTo(songs, opensubsonic.SongOf),
	})
}
