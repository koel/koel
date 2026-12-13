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

func Confirm(r *web.Request) *web.Response {
	user, failure := verifiedUser(r)
	if failure != nil {
		return failure
	}

	codes := twofactor.GenerateRecoveryCodes()
	if err := twofactor.Confirm(r, user, codes); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string][]string{"recovery_codes": codes})
}

func RegenerateRecoveryCodes(r *web.Request) *web.Response {
	user, failure := verifiedUser(r)
	if failure != nil {
		return failure
	}

	codes, err := twofactor.RegenerateRecoveryCodes(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string][]string{"recovery_codes": codes})
}

func Destroy(r *web.Request) *web.Response {
	user, failure := verifiedUser(r)
	if failure != nil {
		return failure
	}

	if err := twofactor.Disable(r, user); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func verifiedUser(r *web.Request) (*models.User, *web.Response) {
	input, err := r.Validate[requests.Code]()
	if err != nil {
		return nil, web.Fail(err)
	}

	user := r.User[models.User]()

	verified, err := twofactor.Verify(r, user, input.Code)
	if err != nil {
		return nil, web.Fail(err)
	}

	if !verified {
		return nil, web.Abortf(http.StatusUnprocessableEntity, "Invalid code.")
	}

	return user, nil
}
