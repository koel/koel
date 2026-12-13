package passwords

import (
	"net/http"

	"go.laravel.com/hash"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/services/login"
	"app/services/sso"
	"app/services/tokens"
)

// Update ends every other session, so the response carries a fresh API token.
func Update(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.SSOProvider != nil && *user.SSOProvider == sso.ReverseProxy {
		return web.Abortf(http.StatusForbidden, "Password is managed by your SSO provider.")
	}

	input, err := r.Validate[requests.ChangePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if user.HasPassword() && (input.CurrentPassword == nil || !hash.Check(*input.CurrentPassword, user.AuthPassword())) {
		return web.Invalid("current_password", "Invalid current password")
	}

	if err := login.ChangePassword(r, user, input.NewPassword); err != nil {
		return web.Fail(err)
	}

	newAPIToken, err := tokens.RefreshAPIToken(r, r.BearerToken())
	if err != nil {
		return web.Fail(err)
	}

	if err := tokens.DestroyOtherSessions(r, *user, newAPIToken); err != nil {
		return web.Fail(err)
	}

	return web.NoContent().WithHeader("Authorization", newAPIToken)
}
