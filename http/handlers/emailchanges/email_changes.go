package emailchanges

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/emailchange"
)

// Confirm takes the signed link that was mailed to the new address.
func Confirm(r *web.Request) *web.Response {
	if err := emailchange.VerifySignature(r, r.URL); err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRouteBy[models.User](r, "user", "public_id")
	if err != nil {
		return web.Fail(err)
	}

	query := r.URL.Query()

	err = emailchange.Confirm(r, &user, emailchange.Confirmation{
		NewEmail:                query.Get("email"),
		CurrentEmailFingerprint: query.Get("current"),
		Token:                   query.Get("token"),
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
