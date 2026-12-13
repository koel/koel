package artists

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
	nameTaken   = "An artist with the same name already exists."
)

func Index(r *web.Request) *web.Response {
	options, err := r.Query[requests.ListOptions]()
	if err != nil {
		return web.Fail(err)
	}

	sort, err := options.ParseSort("name", repositories.ParseArtistSort)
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

	page, err := repositories.PaginateArtists(r, view.Viewer, sort, direction, options.FavoritesOnly, requests.PageRequestOf(r))
	if err != nil {
		return web.Fail(err)
	}

	data, err := resources.Artists(page.Items, view)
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

	artists, err := repositories.GetRandomArtists(r, view.Viewer, randomCount)
	if err != nil {
		return web.Fail(err)
	}

	data, err := resources.Artists(artists, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

func Show(r *web.Request) *web.Response {
	return show(r, r.PathValue("artist"))
}

// Update renames the artist to another one's name by merging the two, when the user asks to and may edit both.
func Update(r *web.Request) *web.Response {
	artist, err := model.FromRoute[models.Artist](r, "artist")
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[requests.UpdateArtist]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateArtist(&artist)); err != nil {
		return web.Fail(err)
	}

	namesake, err := library.EditArtist(r, &artist, input.Edit())
	if err != nil {
		return web.Fail(err)
	}

	if namesake == nil {
		return show(r, artist.ID)
	}

	mayMerge, err := auth.Can(r, policies.MergeArtists(&artist, namesake))
	if err != nil {
		return web.Fail(err)
	}

	if !mayMerge {
		return web.Invalid("name", nameTaken)
	}

	if !input.Merge {
		return web.Abortf(http.StatusConflict, nameTaken)
	}

	if err := library.MergeArtists(r, artist, *namesake); err != nil {
		return web.Fail(err)
	}

	return show(r, namesake.ID)
}

func show(r *web.Request, id string) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	artist, err := repositories.GetArtistForViewer(r, view.Viewer, id)
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resources.Artist(artist, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource)
}
