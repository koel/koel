package values

import "encoding/json/jsontext"

// CredentialRecord is a passkey's credential as laravel/passkeys stores it, web-auth/webauthn-lib's
// CredentialRecord, so PHP and Go read each other's passkeys.
type CredentialRecord struct {
	PublicKeyCredentialID string         `json:"publicKeyCredentialId"`
	Type                  string         `json:"type"`
	Transports            []string       `json:"transports"`
	AttestationType       string         `json:"attestationType"`
	TrustPath             jsontext.Value `json:"trustPath"`
	AAGUID                string         `json:"aaguid"`
	CredentialPublicKey   string         `json:"credentialPublicKey"`
	UserHandle            string         `json:"userHandle"`
	Counter               uint32         `json:"counter"`
	OtherUI               jsontext.Value `json:"otherUI,omitzero"`
	BackupEligible        *bool          `json:"backupEligible,omitzero"`
	BackupStatus          *bool          `json:"backupStatus,omitzero"`
	UVInitialized         *bool          `json:"uvInitialized,omitzero"`
}
