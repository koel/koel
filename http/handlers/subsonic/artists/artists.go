package artists

import (
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/http/requests"
	"app/http/subsonicapi"
	"app/models"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/viewers"
)

func Index(r *web.Request) *web.Response {
	artists, err := getAlbumArtists(r)
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.Answer(r, "artists", opensubsonic.ArtistIndexesOf(artists))
}

// FolderIndex is for clients that browse by folder, with the time of the last change.
func FolderIndex(r *web.Request) *web.Response {
	artists, err := getAlbumArtists(r)
	if err != nil {
		return web.Fail(err)
	}

	indexes := opensubsonic.ArtistIndexesOf(artists)
	indexes.LastModified = opensubsonic.LastChangeOf(artists, date.Now(r))

	return subsonicapi.Answer(r, "indexes", indexes)
}

func getAlbumArtists(r *web.Request) ([]repositories.ArtistWithAlbumCount, error) {
	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return nil, err
	}

	return repositories.GetAlbumArtistsWithAppearances(r, viewer)
}

// Show also has the albums of others that the artist appears on.
func Show(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicID](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	artist, err := repositories.GetArtistWithAlbumCount(r, viewer, input.ID)
	if err != nil {
		return web.Fail(err)
	}

	albums, err := repositories.GetAlbumsOfArtist(r, viewer, artist.Artist)
	if err != nil {
		return web.Fail(err)
	}

	listening, err := repositories.GetAlbumListening(r, viewer, albums)
	if err != nil {
		return web.Fail(err)
	}
	artist.AlbumCount = int64(len(albums))

	return subsonicapi.Answer(r, "artist", opensubsonic.ArtistWithAlbums{
		ArtistID3: opensubsonic.ArtistID3Of(artist),
		Albums:    opensubsonic.AlbumsID3Of(albums, listening),
	})
}
