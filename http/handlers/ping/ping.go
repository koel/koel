// Package ping tells the app that the server is up.
package ping

import "go.laravel.com/web"

func Show(*web.Request) *web.Response {
	return web.Text("")
}
