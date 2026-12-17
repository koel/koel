package twofactorconfirmations

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/services/twofactor"
)

func Store(r *web.Request) *web.Response {
	user, err := requests.VerifiedTwoFactorUser(r)
	if err != nil {
		return web.Fail(err)
	}

	codes := twofactor.GenerateRecoveryCodes()
	if err := twofactor.Confirm(r, user, codes); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string][]string{"recovery_codes": codes})
}
