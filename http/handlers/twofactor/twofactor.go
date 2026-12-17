package twofactor

import (
	"net/http"

	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/services/twofactor"
)

func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.HasTwoFactorEnabled() {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	uri, err := twofactor.Enroll(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"provisioning_uri": uri})
}

func RegenerateRecoveryCodes(r *web.Request) *web.Response {
	user, err := requests.VerifiedTwoFactorUser(r)
	if err != nil {
		return web.Fail(err)
	}

	codes, err := twofactor.RegenerateRecoveryCodes(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string][]string{"recovery_codes": codes})
}

func Destroy(r *web.Request) *web.Response {
	user, err := requests.VerifiedTwoFactorUser(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := twofactor.Disable(r, user); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
