// Package dropboxauthorizations sends admins who set up Dropbox to the page where they let Koel in.
package dropboxauthorizations

import (
	"golang.org/x/oauth2"

	"go.laravel.com/web"

	"app/config"
	"app/services/remotedisk"
)

func Show(r *web.Request) *web.Response {
	login := remotedisk.DropboxLogin(config.Dropbox{AppKey: r.PathValue("key")})

	return web.Redirect(login.AuthCodeURL("", oauth2.SetAuthURLParam("token_access_type", "offline")))
}
