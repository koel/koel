package resources

import (
	"time"

	"app/models"
)

type PasskeyResource struct {
	Type          string     `json:"type"`
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	Authenticator *string    `json:"authenticator"`
	LastUsedAt    *time.Time `json:"last_used_at"`
	CreatedAt     *time.Time `json:"created_at"`
}

func Passkey(passkey models.Passkey) PasskeyResource {
	return PasskeyResource{
		Type:          "passkeys",
		ID:            passkey.ID,
		Name:          passkey.Name,
		Authenticator: passkey.Authenticator(),
		LastUsedAt:    passkey.LastUsedAt,
		CreatedAt:     passkey.CreatedAt,
	}
}
