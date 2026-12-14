package settings

import (
	"cmp"
	"context"

	"go.laravel.com/crypt"

	"app/services"
)

const youTubeAPIKeyKey = "youtube_api_key"

// YouTube tells whether the organization has an API key of its own, and whether Koel can search YouTube, which a key
// for the whole install also allows.
type YouTube struct {
	HasAPIKey bool `json:"has_api_key"`
	Enabled   bool `json:"enabled"`
}

func YouTubeOf(ctx context.Context, organizationID string) (YouTube, error) {
	apiKey, err := storedYouTubeAPIKey(ctx, organizationID)

	return YouTube{
		HasAPIKey: apiKey != "",
		Enabled:   cmp.Or(apiKey, services.From(ctx).Koel.YouTubeAPIKey) != "",
	}, err
}

// YouTubeAPIKeyOf is the organization's own key, or else the one for the whole install. It's empty without either.
func YouTubeAPIKeyOf(ctx context.Context, organizationID string) (string, error) {
	apiKey, err := storedYouTubeAPIKey(ctx, organizationID)

	return cmp.Or(apiKey, services.From(ctx).Koel.YouTubeAPIKey), err
}

// UpdateYouTubeAPIKey stores the key encrypted. An empty one clears it.
func UpdateYouTubeAPIKey(ctx context.Context, organizationID, apiKey string) error {
	if apiKey == "" {
		return write(ctx, youTubeAPIKeyKey, organizationID, "")
	}

	encrypted, err := crypt.EncryptString(ctx, apiKey)
	if err != nil {
		return err
	}

	return write(ctx, youTubeAPIKeyKey, organizationID, encrypted)
}

// storedYouTubeAPIKey is empty for a key that no longer decrypts.
func storedYouTubeAPIKey(ctx context.Context, organizationID string) (string, error) {
	var encrypted string
	if err := read(ctx, youTubeAPIKeyKey, organizationID, &encrypted); encrypted == "" || err != nil {
		return "", err
	}

	apiKey, err := crypt.DecryptString(ctx, encrypted)
	if err != nil {
		return "", nil
	}

	return apiKey, nil
}
