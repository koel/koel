package models

import (
	_ "embed"
	"encoding/json/v2"
	"sync"
)

// unknownAAGUID is what authenticators that keep their make to themselves send.
const unknownAAGUID = "00000000-0000-0000-0000-000000000000"

//go:embed aaguids.json
var aaguidsJSON []byte

var authenticatorNames = sync.OnceValue(func() map[string]string {
	var names map[string]string
	if err := json.Unmarshal(aaguidsJSON, &names); err != nil {
		panic(err)
	}

	return names
})

// Authenticator names the passkey's authenticator from its AAGUID, as laravel/passkeys does.
func (passkey Passkey) Authenticator() *string {
	aaguid := passkey.Credential.V.AAGUID
	if aaguid == unknownAAGUID {
		return nil
	}

	name, known := authenticatorNames()[aaguid]
	if !known {
		return nil
	}

	return &name
}
