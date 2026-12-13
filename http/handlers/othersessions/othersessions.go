package othersessions

import (
	"go.laravel.com/web"

	"app/models"
	"app/services/tokens"
)

func Destroy(r *web.Request) *web.Response {
	if err := tokens.DestroyOtherSessions(r, *r.User[models.User](), r.BearerToken()); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
