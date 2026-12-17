// Package starred lists what the user starred, which are Koel's favorites.
package starred

import (
	"slices"

	"go.laravel.com/web"

	"app/http/subsonicapi"
	"app/models"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/viewers"
)

// Index has no episodes, which Subsonic only lists with their podcasts.
func Index(r *web.Request) *web.Response {
	return answerWithFavorites(r, "starred2")
}

func FolderIndex(r *web.Request) *web.Response {
	return answerWithFavorites(r, "starred")
}

func answerWithFavorites(r *web.Request, name string) *web.Response {
	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	artists, err := repositories.GetFavoriteArtists(r, viewer)
	if err != nil {
		return web.Fail(err)
	}

	albums, err := repositories.GetFavoriteAlbums(r, viewer)
	if err != nil {
		return web.Fail(err)
	}

	listening, err := repositories.GetAlbumListening(r, viewer, albums)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetFavoriteSongs(r, viewer)
	if err != nil {
		return web.Fail(err)
	}
	songs = slices.DeleteFunc(songs, models.Song.IsEpisode)

	return subsonicapi.Answer(r, name, opensubsonic.Matches[opensubsonic.AlbumID3]{
		Artists: opensubsonic.MapTo(artists, opensubsonic.ArtistID3Of),
		Albums:  opensubsonic.AlbumsID3Of(albums, listening),
		Songs:   opensubsonic.MapTo(songs, opensubsonic.SongOf),
	})
}
