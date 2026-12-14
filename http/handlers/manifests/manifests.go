// Package manifests lets browsers install Koel and its remote controller as apps.
package manifests

import (
	"go.laravel.com/web"

	"app/services/pages"
)

func Show(r *web.Request) *web.Response {
	return respond(pages.AppManifestOf(r))
}

func ShowRemote(r *web.Request) *web.Response {
	return respond(pages.RemoteManifestOf(r))
}

func respond(manifest pages.Manifest, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(manifest).WithHeader("Content-Type", "application/manifest+json")
}
