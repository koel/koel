package albums

import (
	"net/http"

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

const (
	randomCount = 15
	nameTaken   = "An album with the same name already exists for this artist."
)

func Index(r *web.Request) *web.Response {
	options, err := r.Query[requests.ListOptions]()
	if err != nil {
		return web.Fail(err)
	}

	sort, err := options.ParseSort("name", repositories.ParseAlbumSort)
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

	page, err := repositories.PaginateAlbums(r, view.Viewer, sort, direction, options.FavoritesOnly, requests.PageRequestOf(r))
	if err != nil {
		return web.Fail(err)
	}

	data, err := resources.Albums(page.Items, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Page(r, page, data))
}

func Random(r *web.Request) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	albums, err := repositories.GetRandomAlbums(r, view.Viewer, randomCount)
	if err != nil {
		return web.Fail(err)
	}

	data, err := resources.Albums(albums, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

func Show(r *web.Request) *web.Response {
	return show(r, r.PathValue("album"))
}

// Update renames the album to another one's name by merging the two, when the user asks to and may edit both.
func Update(r *web.Request) *web.Response {
	album, err := model.FromRoute[models.Album](r, "album")
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[requests.UpdateAlbum]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateAlbum(&album)); err != nil {
		return web.Fail(err)
	}

	namesake, err := library.EditAlbum(r, &album, input.Edit())
	if err != nil {
		return web.Fail(err)
	}

	if namesake == nil {
		return show(r, album.ID)
	}

	mayMerge, err := auth.Can(r, policies.MergeAlbums(&album, namesake))
	if err != nil {
		return web.Fail(err)
	}

	if !mayMerge {
		return web.Invalid("name", nameTaken)
	}

	if !input.Merge {
		return web.Abortf(http.StatusConflict, nameTaken)
	}

	if err := library.MergeAlbums(r, album, *namesake); err != nil {
		return web.Fail(err)
	}

	return show(r, namesake.ID)
}

func show(r *web.Request, id string) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	album, err := repositories.GetAlbumForViewer(r, view.Viewer, id)
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resources.Album(album, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource)
}
