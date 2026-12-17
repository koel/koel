package searches

import (
	"strings"

	"go.laravel.com/web"

	"app/http/requests"
	"app/http/subsonicapi"
	"app/models"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/viewers"
)

const defaultCount = 20

func Index(r *web.Request) *web.Response {
	found, err := search(r)
	if err != nil {
		return web.Fail(err)
	}

	listening, err := repositories.GetAlbumListening(r, found.viewer, found.albums)
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.Answer(r, "searchResult3", opensubsonic.Matches[opensubsonic.AlbumID3]{
		Artists: opensubsonic.MapTo(found.artists, opensubsonic.ArtistID3Of),
		Albums:  opensubsonic.AlbumsID3Of(found.albums, listening),
		Songs:   opensubsonic.MapTo(found.songs, opensubsonic.SongOf),
	})
}

// FolderIndex is for clients that browse by folder.
func FolderIndex(r *web.Request) *web.Response {
	found, err := search(r)
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.Answer(r, "searchResult2", opensubsonic.Matches[opensubsonic.AlbumDirectory]{
		Artists: opensubsonic.MapTo(found.artists, opensubsonic.ArtistID3Of),
		Albums:  opensubsonic.MapTo(found.albums, opensubsonic.AlbumDirectoryOf),
		Songs:   opensubsonic.MapTo(found.songs, opensubsonic.SongOf),
	})
}

type matches struct {
	viewer  repositories.Viewer
	artists []repositories.ArtistWithAlbumCount
	albums  []models.Album
	songs   []models.Song
}

// search takes a blank query, also one in quotes, for the whole library, which clients page through to copy it.
func search(r *web.Request) (matches, error) {
	input, err := subsonicapi.Input[requests.SubsonicSearch](r)
	if err != nil {
		return matches{}, err
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return matches{}, err
	}

	artistWindow := windowOf(input.ArtistCount, input.ArtistOffset)
	albumWindow := windowOf(input.AlbumCount, input.AlbumOffset)
	songWindow := windowOf(input.SongCount, input.SongOffset)

	if strings.Trim(input.Query, `"' `) == "" {
		return browse(r, viewer, artistWindow, albumWindow, songWindow)
	}

	found := matches{viewer: viewer}
	if found.artists, err = repositories.SearchArtistsWithAlbumCounts(r, viewer, input.Query, artistWindow); err != nil {
		return matches{}, err
	}

	if found.albums, err = repositories.SearchAlbums(r, viewer, input.Query, false, albumWindow); err != nil {
		return matches{}, err
	}

	found.songs, err = repositories.SearchSongs(r, viewer, input.Query, songWindow)

	return found, err
}

func browse(r *web.Request, viewer repositories.Viewer, artists, albums, songs repositories.Window) (matches, error) {
	var err error

	found := matches{viewer: viewer}
	if found.artists, err = repositories.GetAlbumArtistsInWindow(r, viewer, artists); err != nil {
		return matches{}, err
	}

	if found.albums, err = repositories.GetAlbumsInWindow(r, viewer, repositories.AlbumsByName, albums); err != nil {
		return matches{}, err
	}

	found.songs, err = repositories.GetSongsInWindow(r, viewer, songs)

	return found, err
}

func windowOf(count *int, offset int) repositories.Window {
	if count == nil {
		return repositories.Window{Limit: defaultCount, Offset: offset}
	}

	return repositories.Window{Limit: *count, Offset: offset}
}
