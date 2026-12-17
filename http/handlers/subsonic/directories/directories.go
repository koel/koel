// Package directories shows the library as folders, for clients that browse that way: an artist is a directory of
// albums, and an album one of songs.
package directories

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/http/subsonicapi"
	"app/models"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/subsonic"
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

	albums, err := repositories.GetAlbumsInOrder(r, viewer, []string{input.ID})
	if err != nil {
		return web.Fail(err)
	}

	if len(albums) > 0 {
		return showAlbum(r, viewer, albums[0])
	}

	artists, err := repositories.GetArtistsInOrder(r, viewer, []string{input.ID})
	if err != nil {
		return web.Fail(err)
	}

	if len(artists) == 0 {
		return web.Fail(subsonic.NotFound("Directory not found."))
	}

	return showArtist(r, viewer, artists[0].Artist)
}

func showAlbum(r *web.Request, viewer repositories.Viewer, album models.Album) *web.Response {
	songs, err := repositories.GetSongsOnAlbum(r, viewer, album)
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.Answer(r, "directory", opensubsonic.Directory[opensubsonic.Song]{
		ID:       album.ID,
		Parent:   album.ArtistID,
		Name:     album.Name(),
		Children: opensubsonic.MapTo(songs, opensubsonic.SongOf),
	})
}

func showArtist(r *web.Request, viewer repositories.Viewer, artist models.Artist) *web.Response {
	albums, err := repositories.GetAlbumsOfArtist(r, viewer, artist)
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.Answer(r, "directory", opensubsonic.Directory[opensubsonic.AlbumDirectory]{
		ID:       artist.ID,
		Name:     artist.Name(),
		Children: opensubsonic.MapTo(albums, opensubsonic.AlbumDirectoryOf),
	})
}
