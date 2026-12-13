package passkeys

import (
	"encoding/json/v2"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/login"
	"app/services/passkeys"
)

func Index(r *web.Request) *web.Response {
	stored, err := repositories.GetPasskeysOfUser(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	list := make([]resources.PasskeyResource, 0, len(stored))
	for _, passkey := range stored {
		list = append(list, resources.Passkey(passkey))
	}

	return web.JSON(list)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.StorePasskey]()
	if err != nil {
		return web.Fail(err)
	}

	credential, failure := publicKeyCredential(input.Credential)
	if failure != nil {
		return failure
	}

	passkey, err := passkeys.RegisterPasskey(r, passkeys.RelyingPartyOf(r), *r.User[models.User](), input.Name, credential)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(resources.Passkey(passkey))
}

func Destroy(r *web.Request) *web.Response {
	passkey, err := model.FromRoute[models.Passkey](r, "passkey")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeletePasskey(&passkey)); err != nil {
		return web.Fail(err)
	}

	if err := passkeys.DeletePasskey(r, passkey); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func LoginOptions(r *web.Request) *web.Response {
	options, err := passkeys.GenerateLoginOptions(r, passkeys.RelyingPartyOf(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(options)
}

func Login(r *web.Request) *web.Response {
	input, err := r.Validate[requests.PasskeyLogin]()
	if err != nil {
		return web.Fail(err)
	}

	credential, failure := publicKeyCredential(input.Credential)
	if failure != nil {
		return failure
	}

	user, err := passkeys.VerifyLogin(r, passkeys.RelyingPartyOf(r), input.LoginToken, credential)
	if err != nil {
		return web.Fail(err)
	}

	if user == nil {
		return web.Abortf(http.StatusUnauthorized, "Invalid credentials")
	}

	composite, err := login.LogIn(r, *user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(composite)
}

func ConfirmationOptions(r *web.Request) *web.Response {
	options, err := passkeys.GenerateConfirmationOptions(r, passkeys.RelyingPartyOf(r), *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(options)
}

// RegistrationOptions first confirms who's asking, with a passkey or with the password and two-factor code.
func RegistrationOptions(r *web.Request) *web.Response {
	input, err := r.Validate[requests.PasskeyRegistrationOptions]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	party := passkeys.RelyingPartyOf(r)

	if input.Credential != nil {
		credential, failure := publicKeyCredential(input.Credential)
		if failure != nil {
			return failure
		}

		err = passkeys.ConfirmIdentityWithPasskey(r, party, *user, credential)
	} else {
		err = passkeys.ConfirmIdentityWithPassword(r, user, input.Password, input.Code)
	}

	if err != nil {
		return web.Fail(err)
	}

	options, err := passkeys.GenerateRegistrationOptions(r, party, *user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(options)
}

func publicKeyCredential(input map[string]any) ([]byte, *web.Response) {
	if input["type"] != "public-key" {
		return nil, web.Invalid("credential", "Invalid passkey credential.")
	}

	credential, err := json.Marshal(input)
	if err != nil {
		return nil, web.Invalid("credential", "Invalid passkey credential.")
	}

	return credential, nil
}
