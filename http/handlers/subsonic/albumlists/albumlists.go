// Package albumlists lists albums by what the client asks for, such as the newest or the most played ones.
package albumlists

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/http/subsonicapi"
	"app/models"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/viewers"
)

const defaultSize = 10

func Index(r *web.Request) *web.Response {
	viewer, albums, err := getAlbums(r)
	if err != nil {
		return web.Fail(err)
	}

	listening, err := repositories.GetAlbumListening(r, viewer, albums)
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.Answer(r, "albumList2", map[string]any{"album": opensubsonic.AlbumsID3Of(albums, listening)})
}

// FolderIndex is for clients that browse by folder.
func FolderIndex(r *web.Request) *web.Response {
	_, albums, err := getAlbums(r)
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.Answer(r, "albumList", map[string]any{"album": opensubsonic.MapTo(albums, opensubsonic.AlbumDirectoryOf)})
}

func getAlbums(r *web.Request) (repositories.Viewer, []models.Album, error) {
	input, err := subsonicapi.Input[requests.SubsonicAlbumList](r)
	if err != nil {
		return repositories.Viewer{}, nil, err
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return repositories.Viewer{}, nil, err
	}

	window := repositories.Window{Limit: defaultSize, Offset: input.Offset}
	if input.Size != nil {
		window.Limit = *input.Size
	}

	if input.Type == requests.SubsonicRandomAlbums {
		albums, err := repositories.GetRandomAlbums(r, viewer, window.Limit)

		return viewer, albums, err
	}

	albums, err := repositories.GetAlbumsInWindow(r, viewer, listOf(input), window)

	return viewer, albums, err
}

func listOf(input requests.SubsonicAlbumList) repositories.AlbumList {
	switch input.Type {
	case requests.SubsonicFrequentAlbums:
		return repositories.MostPlayedAlbums
	case requests.SubsonicStarredAlbums:
		return repositories.FavoriteAlbums
	case requests.SubsonicRecentAlbums:
		return repositories.RecentlyPlayedAlbums
	case requests.SubsonicHighestAlbums:
		return repositories.HighestRatedAlbums
	case requests.SubsonicAlbumsByYear:
		return repositories.AlbumsOfYears(*input.FromYear, *input.ToYear)
	case requests.SubsonicAlbumsByGenre:
		return repositories.AlbumsInGenre(*input.Genre)
	case requests.SubsonicAlbumsByName:
		return repositories.AlbumsByName
	case requests.SubsonicAlbumsByArtistName:
		return repositories.AlbumsByArtistName
	default:
		return repositories.NewestAlbums
	}
}
