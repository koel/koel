// Package folders browses the folders of the media library.
package folders

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/repositories"
	"app/resources"
)

func Index(r *web.Request) *web.Response {
	current, err := requests.BrowsableFolder(r)
	if err != nil {
		return web.Fail(err)
	}

	var ancestors []models.Folder
	if current != nil {
		if ancestors, err = repositories.GetFolderAncestors(r, *current); err != nil {
			return web.Fail(err)
		}
	}

	subfolders, err := repositories.GetBrowsableSubfolders(r, *r.User[models.User](), current)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.FolderView(current, ancestors, subfolders))
}
