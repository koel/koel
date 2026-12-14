// Package home shows the page that loads Koel's web app.
package home

import (
	"log/slog"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/web"

	"app/services"
	"app/services/login"
	"app/services/pages"
	"app/services/sso"
	"app/services/tokens"
)

const demoAccountKey = "demo_account"

type page struct {
	pages.Shell
	App         pages.AppGlobals
	DemoAccount any
	AuthToken   *tokens.Composite
}

// Show first gives a visitor of the demo an account. Behind a proxy that logs users in, the one it names is logged
// in already.
func Show(r *web.Request) *web.Response {
	if err := services.From(r).Frontend.CheckBuild(r); err != nil {
		return web.Text(err.Error()).WithStatus(http.StatusServiceUnavailable)
	}

	demoAccount := r.Session().Get(demoAccountKey)
	if services.From(r).Koel.IsDemo && demoAccount == nil {
		return web.Redirect("/demo/new-session")
	}

	shell, err := pages.ShellOf(r)
	if err != nil {
		return web.Fail(err)
	}

	app, err := pages.AppGlobalsOf(r)
	if err != nil {
		return web.Fail(err)
	}

	authToken, err := proxyAuthToken(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("home", page{Shell: shell, App: app, DemoAccount: demoAccount, AuthToken: authToken}).
		WithHeader("Cache-Control", "no-store")
}

// proxyAuthToken is nil when no proxy names a user. One that Koel can't log in gets the login form.
func proxyAuthToken(r *web.Request) (*tokens.Composite, error) {
	if services.From(r).Koel.IsDemo || !services.From(r).SSO.ProxyAuthEnabled {
		return nil, nil
	}

	plus, err := services.IsPlus(r)
	if !plus || err != nil {
		return nil, err
	}

	user, err := sso.ProxyAuthenticatedUser(r, r.RemoteAddr, r.Header)
	if err != nil {
		slog.ErrorContext(r, "Failed to create or update the user that the proxy names", "error", err)

		return nil, nil
	}

	if user == nil {
		return nil, nil
	}

	token, err := login.LogIn(r, *user)

	return &token, err
}

// ShowDeepLink loads the app for its own URLs. An unknown API path or a missing file stays unknown, so a cover that
// isn't there doesn't come back as a page.
func ShowDeepLink(r *web.Request) *web.Response {
	if !services.From(r).Koel.UsesCleanURLs || isOutsideApp(r.URL.Path) {
		return web.Abort(http.StatusNotFound)
	}

	return Show(r)
}

var (
	foldersOutsideApp = []string{"/api/", "/rest/", "/storage/", "/build/", "/img/", "/vendor/"}
	fileExtension     = regexp.MustCompile(`^\.[A-Za-z0-9]+$`)
)

func isOutsideApp(urlPath string) bool {
	return fileExtension.MatchString(path.Ext(urlPath)) || slices.ContainsFunc(foldersOutsideApp, func(folder string) bool {
		return strings.HasPrefix(urlPath, folder)
	})
}
