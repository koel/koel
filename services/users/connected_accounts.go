package users

import (
	"context"

	"go.laravel.com/crypt"

	"app/models"
	"app/values"
)

// SaveLastFMSessionKey connects the user's Last.fm account, or disconnects it without a key.
func SaveLastFMSessionKey(ctx context.Context, user models.User, sessionKey string) error {
	encrypted, err := encryptUnlessEmpty(ctx, sessionKey)
	if err != nil {
		return err
	}

	return changeParsedPreferences(ctx, user, func(preferences *values.UserPreferences) {
		preferences.LastFMSessionKey = encrypted
	})
}

// SaveListenBrainzToken connects the user's ListenBrainz account, or disconnects it without a token.
func SaveListenBrainzToken(ctx context.Context, user models.User, token string) error {
	encrypted, err := encryptUnlessEmpty(ctx, token)
	if err != nil {
		return err
	}

	return changeParsedPreferences(ctx, user, func(preferences *values.UserPreferences) {
		preferences.ListenBrainzToken = encrypted
	})
}

func encryptUnlessEmpty(ctx context.Context, secret string) (*string, error) {
	if secret == "" {
		return nil, nil
	}

	encrypted, err := crypt.EncryptString(ctx, secret)

	return &encrypted, err
}
