// Package remote shows the page that controls Koel from another device.
package remote

import (
	"net/http"

	"go.laravel.com/web"

	"app/services"
	"app/services/pages"
)

func Show(r *web.Request) *web.Response {
	if err := services.From(r).Frontend.CheckBuild(r); err != nil {
		return web.Text(err.Error()).WithStatus(http.StatusServiceUnavailable)
	}

	shell, err := pages.ShellOf(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("remote", shell).WithHeader("Cache-Control", "no-store")
}
