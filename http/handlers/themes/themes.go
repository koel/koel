package themes

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/themes"
)

func Index(r *web.Request) *web.Response {
	found, err := repositories.GetThemesOfUser(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.Themes(found, view))
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.StoreTheme]()
	if err != nil {
		return web.Fail(err)
	}

	theme, err := themes.Create(r, *r.User[models.User](), input.Design())
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(resources.Theme(theme, view))
}

func Destroy(r *web.Request) *web.Response {
	theme, err := repositories.GetTheme(r, r.PathValue("theme"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.OwnTheme(&theme)); err != nil {
		return web.Fail(err)
	}

	if err := themes.Delete(r, theme); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
