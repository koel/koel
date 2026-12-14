package settings

import (
	"context"

	"go.laravel.com/crypt"

	"app/enums"
)

const aiKey = "ai"

// AI is the lab that runs the organization's assistant. Keep the key away from browsers, logs and errors.
type AI struct {
	Enabled  bool
	Provider enums.AIProvider
	APIKey   string
}

type storedAI struct {
	Enabled  bool              `json:"enabled"`
	Provider *enums.AIProvider `json:"provider"`
	APIKey   *string           `json:"api_key"`
}

func (ai AI) IsUsable() bool {
	return ai.Enabled && ai.Provider.IsKnown() && ai.APIKey != ""
}

// KeyFor is the stored key when it's one of the provider's.
func (ai AI) KeyFor(provider enums.AIProvider) string {
	if ai.Provider != provider {
		return ""
	}

	return ai.APIKey
}

// AIOf gives no provider for an unknown one, and no key for one that no longer decrypts.
func AIOf(ctx context.Context, organizationID string) (AI, error) {
	var stored storedAI
	if err := read(ctx, aiKey, organizationID, &stored); err != nil {
		return AI{}, err
	}

	ai := AI{Enabled: stored.Enabled}
	if stored.Provider != nil && stored.Provider.IsKnown() {
		ai.Provider = *stored.Provider
	}

	if stored.APIKey != nil && *stored.APIKey != "" {
		if apiKey, err := crypt.DecryptString(ctx, *stored.APIKey); err == nil {
			ai.APIKey = apiKey
		}
	}

	return ai, nil
}

// UpdateAI keeps the stored key when the settings come without one for the same provider.
func UpdateAI(ctx context.Context, organizationID string, ai AI) (AI, error) {
	if ai.APIKey == "" {
		current, err := AIOf(ctx, organizationID)
		if err != nil {
			return AI{}, err
		}
		ai.APIKey = current.KeyFor(ai.Provider)
	}

	stored := storedAI{Enabled: ai.Enabled, Provider: &ai.Provider}
	if ai.APIKey != "" {
		encrypted, err := crypt.EncryptString(ctx, ai.APIKey)
		if err != nil {
			return AI{}, err
		}
		stored.APIKey = &encrypted
	}

	return ai, write(ctx, aiKey, organizationID, stored)
}
