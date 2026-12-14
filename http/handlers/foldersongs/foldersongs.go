// Package foldersongs lists the songs in folders of the media library.
package foldersongs

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/repositories"
	"app/resources"
)

func Index(r *web.Request) *web.Response {
	folder, err := requests.BrowsableFolder(r)
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetSongsInFolder(r, view.Viewer, folder)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.SongFiles(songs, view))
}

func Paginate(r *web.Request) *web.Response {
	folder, err := requests.BrowsableFolder(r)
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	page, err := repositories.PaginateLocalSongsInFolder(r, view.Viewer, folder, requests.PageRequestOf(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Page(r, page, resources.SongFiles(page.Items, view)))
}

// ByFolders lists the songs anywhere in the folders, and passes over folders the user may not browse.
func ByFolders(r *web.Request) *web.Response {
	input, err := r.Validate[requests.Folders]()
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	folders, err := repositories.GetBrowsableFolders(r, view.Viewer.User, input.IDs)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := repositories.GetSongsUnderFolders(r, view.Viewer, folders)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.SongFiles(songs, view))
}
