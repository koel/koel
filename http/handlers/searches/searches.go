package searches

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/resources"
	"app/services/searching"
)

// Index answers with the best few matches of each kind.
func Index(r *web.Request) *web.Response {
	input, err := r.Query[requests.Search]()
	if err != nil {
		return web.Fail(err)
	}

	keywords, err := input.Keywords()
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	data, err := resources.Excerpt(searching.SearchExcerpt(r, view.Viewer, keywords), view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}
