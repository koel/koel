// Package middleware holds Koel's request guards and other middleware.
package middleware

import (
	"database/sql"
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services/audiourls"
	"app/services/tokens"
)

// APITokens gives full API access to a token with every ability.
var APITokens = auth.Via(func(r *web.Request) (*models.User, error) {
	plainText := r.BearerToken()
	if plainText == "" {
		return nil, nil
	}

	return tokens.UserWithAbility(r, plainText, tokens.EveryAbility)
})

// AudioTokens plays and downloads audio, from a link signed for a user, an API token or an audio-only token. Audio
// players can't send headers, so the token may also come in the t or api_token query parameter. Anything else gets
// a plain 401, which an audio element takes better than a redirect to the login page.
var AudioTokens = auth.Via(func(r *web.Request) (*models.User, error) {
	user, err := audioUser(r)
	if user == nil && err == nil {
		return nil, unauthorized
	}

	return user, err
})

var unauthorized = &web.Error{Status: http.StatusUnauthorized}

func audioUser(r *web.Request) (*models.User, error) {
	query := r.URL.Query()

	if audiourls.HasValidRelativeSignature(r, r.URL) {
		return userSignedFor(r, query.Get("user"))
	}

	plainText := r.BearerToken()
	if plainText == "" {
		plainText = query.Get("api_token")
	}

	if plainText == "" {
		plainText = query.Get("t")
	}

	if plainText == "" {
		return nil, nil
	}

	return tokens.UserWithAbility(r, plainText, tokens.AudioAbility)
}

// userSignedFor turns away a user who is leaving.
func userSignedFor(r *web.Request, publicID string) (*models.User, error) {
	user, err := repositories.GetUserByPublicID(r, publicID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, web.Errorf(http.StatusNotFound, "No query results for model `User`.")
	}

	if err != nil {
		return nil, err
	}

	if user.IsPendingDeletion() {
		return nil, unauthorized
	}

	return &user, nil
}
