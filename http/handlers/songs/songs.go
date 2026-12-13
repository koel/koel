package songs

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/library"
)

// Index takes several sorts, separated by commas.
func Index(r *web.Request) *web.Response {
	options, err := r.Query[requests.ListOptions]()
	if err != nil {
		return web.Fail(err)
	}

	sorts, err := options.ParseSort("songs.title_sort", repositories.ParseSongSorts)
	if err != nil {
		return web.Fail(err)
	}

	direction, err := options.Direction()
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	page, err := repositories.PaginateSongs(r, view.Viewer, sorts, direction, requests.PageRequestOf(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Page(r, page, resources.Songs(page.Items, view)))
}

func Show(r *web.Request) *web.Response {
	song, err := model.FromRoute[models.Song](r, "song")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AccessSong(&song)); err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	song, err = repositories.GetSongForViewer(r, view.Viewer, song.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Song(song, view))
}

// Update answers with what the edit changed, created and left empty, so the app can update its lists.
func Update(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UpdateSongs]()
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetSongsByIDs(r, input.Songs)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.EditSongs(songs)); err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	result, err := library.EditSongs(r, view.Viewer, input.Songs, input.Edit())
	if err != nil {
		return web.Fail(err)
	}

	albums, err := repositories.GetStandardAlbums(r, view.Viewer, albumIDsOf(result.Songs))
	if err != nil {
		return web.Fail(err)
	}

	artists, err := repositories.GetStandardArtists(r, view.Viewer, artistIDsOf(result.Songs))
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resources.SongEdit(result, albums, artists, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource)
}

func Destroy(r *web.Request) *web.Response {
	input, err := r.Validate[requests.DeleteSongs]()
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetSongsByIDs(r, input.Songs)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeleteSongs(songs)); err != nil {
		return web.Fail(err)
	}

	if err := library.DeleteSongs(r, input.Songs); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func albumIDsOf(songs []models.Song) []string {
	var ids []string
	for _, song := range songs {
		if song.AlbumID != nil {
			ids = append(ids, *song.AlbumID)
		}
	}

	return ids
}

// artistIDsOf includes the album artists.
func artistIDsOf(songs []models.Song) []string {
	var ids []string
	for _, song := range songs {
		if song.ArtistID != nil {
			ids = append(ids, *song.ArtistID)
		}

		if song.Album != nil {
			ids = append(ids, song.Album.ArtistID)
		}
	}

	return ids
}
