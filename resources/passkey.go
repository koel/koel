package resources

import (
	"app/models"
)

type PasskeyResource struct {
	Type          string  `json:"type"`
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Authenticator *string `json:"authenticator"`
	LastUsedAt    *string `json:"last_used_at"`
	CreatedAt     *string `json:"created_at"`
}

func Passkey(passkey models.Passkey) PasskeyResource {
	return PasskeyResource{
		Type:          "passkeys",
		ID:            passkey.ID,
		Name:          passkey.Name,
		Authenticator: passkey.Authenticator(),
		LastUsedAt:    formatDate(passkey.LastUsedAt),
		CreatedAt:     formatDate(passkey.CreatedAt),
	}
}
