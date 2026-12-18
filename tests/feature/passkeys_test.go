package feature_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json/v2"
	"math/big"
	"testing"
	"time"

	"github.com/fxamacker/cbor/v2"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const appleAAGUID = "fbfc3007-154e-4ecc-8c0b-6e020557d7bd"

var appleAAGUIDBytes = []byte{0xfb, 0xfc, 0x30, 0x07, 0x15, 0x4e, 0x4e, 0xcc, 0x8c, 0x0b, 0x6e, 0x02, 0x05, 0x57, 0xd7, 0xbd}

// authenticator is a platform authenticator in software: it signs with a P-256 key as a real one does.
type authenticator struct {
	key          *ecdsa.PrivateKey
	credentialID []byte
	origin       string
	rpID         string
}

func newAuthenticator(t *testing.T) *authenticator {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	return &authenticator{key: key, credentialID: []byte("koel-credential!"), origin: "http://localhost", rpID: "localhost"}
}

func (device *authenticator) create(t *testing.T, options map[string]any) map[string]any {
	publicKey, err := device.key.PublicKey.ECDH()
	if err != nil {
		t.Fatal(err)
	}

	point := publicKey.Bytes()
	coseKey := mustCBOR(t, map[int]any{1: 2, 3: -7, -1: 1, -2: point[1:33], -3: point[33:]})

	authenticatorData := device.authenticatorData(0x45, 0)
	authenticatorData = append(authenticatorData, appleAAGUIDBytes...)
	authenticatorData = binary.BigEndian.AppendUint16(authenticatorData, uint16(len(device.credentialID)))
	authenticatorData = append(authenticatorData, device.credentialID...)
	authenticatorData = append(authenticatorData, coseKey...)

	attestationObject := mustCBOR(t, map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": authenticatorData})

	return map[string]any{
		"id":    encode(device.credentialID),
		"rawId": encode(device.credentialID),
		"type":  "public-key",
		"response": map[string]any{
			"clientDataJSON":    encode(device.clientData(t, "webauthn.create", options)),
			"attestationObject": encode(attestationObject),
			"transports":        []string{"internal"},
		},
		"clientExtensionResults": map[string]any{},
	}
}

func (device *authenticator) get(t *testing.T, options map[string]any, counter uint32, userHandle string) map[string]any {
	clientData := device.clientData(t, "webauthn.get", options)
	authenticatorData := device.authenticatorData(0x05, counter)
	clientDataHash := sha256.Sum256(clientData)
	digest := sha256.Sum256(append(authenticatorData, clientDataHash[:]...))

	signature, err := ecdsa.SignASN1(rand.Reader, device.key, digest[:])
	if err != nil {
		t.Fatal(err)
	}

	return map[string]any{
		"id":    encode(device.credentialID),
		"rawId": encode(device.credentialID),
		"type":  "public-key",
		"response": map[string]any{
			"clientDataJSON":    encode(clientData),
			"authenticatorData": encode(authenticatorData),
			"signature":         encode(signature),
			"userHandle":        userHandle,
		},
		"clientExtensionResults": map[string]any{},
	}
}

func (device *authenticator) clientData(t *testing.T, kind string, options map[string]any) []byte {
	data, err := json.Marshal(map[string]any{"type": kind, "challenge": options["challenge"], "origin": device.origin, "crossOrigin": false})
	if err != nil {
		t.Fatal(err)
	}

	return data
}

func (device *authenticator) authenticatorData(flags byte, counter uint32) []byte {
	rpIDHash := sha256.Sum256([]byte(device.rpID))
	data := append(rpIDHash[:], flags)

	return binary.BigEndian.AppendUint32(data, counter)
}

func mustCBOR(t *testing.T, value any) []byte {
	mode, err := cbor.CanonicalEncOptions().EncMode()
	if err != nil {
		t.Fatal(err)
	}

	data, err := mode.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}

	return data
}

func encode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

func newPasskeyClient(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	return tests.New(t, append([]laraveltest.Option{laraveltest.Env(map[string]string{"APP_URL": "http://localhost"})}, with...)...)
}

// registerPasskey returns the user handle the registration options gave.
func registerPasskey(t *testing.T, client *laraveltest.Client, user models.User, device *authenticator) string {
	options := client.ActingAs(&user).
		PostJSON("/api/me/passkeys/registration-options", map[string]string{"password": factories.Password}).
		AssertOK().
		JSON[map[string]any]()

	client.ActingAs(&user).
		PostJSON("/api/me/passkeys", map[string]any{"name": "My Mac", "credential": device.create(t, options)}).
		AssertCreated()

	return options["user"].(map[string]any)["id"].(string)
}

func logInWithPasskey(t *testing.T, client *laraveltest.Client, device *authenticator, userHandle string) *webtest.Response {
	login := client.GetJSON("/api/me/passkey-login-options").AssertOK().JSON[map[string]any]()

	return client.PostJSON("/api/me/passkey-login", map[string]any{
		"login_token": login["login_token"],
		"credential":  device.get(t, login["options"].(map[string]any), 1, userHandle),
	})
}

func TestAUserAddsAPasskeyAndLogsInWithIt(t *testing.T) {
	client := newPasskeyClient(t)
	user := client.Create(factories.User)
	device := newAuthenticator(t)
	userHandle := registerPasskey(t, client, user, device)

	client.ActingAs(&user).GetJSON("/api/me/passkeys").
		AssertOK().
		AssertJSONPath("0.name", "My Mac").
		AssertJSONPath("0.authenticator", "Apple Passwords")

	passkey, _ := model.Query[models.Passkey]().First(client.Context())
	if record := passkey.Credential.V; record.PublicKeyCredentialID != encode(device.credentialID) ||
		record.AAGUID != appleAAGUID || record.UserHandle != userHandle {
		t.Fatalf("unexpected credential record %+v", record)
	}

	logInWithPasskey(t, client, device, userHandle).
		AssertOK().
		AssertJSONStructure([]any{"token", "audio-token"})

	used, _ := model.Find[models.Passkey](client.Context(), passkey.ID)
	if used.Credential.V.Counter != 1 || used.LastUsedAt == nil {
		t.Fatalf("the passkey's use should be recorded: %+v", used)
	}

	if err := model.Update(client.Context(), &used, map[string]any{"last_used_at": time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).GetJSON("/api/me/passkeys").AssertJSONPath("0.last_used_at", "2026-01-02T03:04:05.000000Z")
}

func TestAPasskeyLoginSkipsTheTwoFactorChallenge(t *testing.T) {
	client := newPasskeyClient(t)
	user := client.Create(factories.User)
	device := newAuthenticator(t)
	userHandle := registerPasskey(t, client, user, device)

	if err := model.Update(client.Context(), &user, map[string]any{"two_factor_confirmed_at": client.Now()}); err != nil {
		t.Fatal(err)
	}

	logInWithPasskey(t, client, device, userHandle).AssertOK().AssertJSONMissingPath("two_factor")
}

func TestAPasskeyTheVerificationRejectsCannotLogIn(t *testing.T) {
	client := newPasskeyClient(t)
	user := client.Create(factories.User)
	userHandle := registerPasskey(t, client, user, newAuthenticator(t))

	logInWithPasskey(t, client, newAuthenticator(t), userHandle).
		AssertUnprocessable().
		AssertInvalidMessage("credential", "Unable to verify this passkey.")
}

func TestAPasskeyWhoseCounterDidNotGoUpCannotLogIn(t *testing.T) {
	client := newPasskeyClient(t)
	user := client.Create(factories.User)
	device := newAuthenticator(t)
	userHandle := registerPasskey(t, client, user, device)

	logInWithPasskey(t, client, device, userHandle).AssertOK()
	logInWithPasskey(t, client, device, userHandle).
		AssertUnprocessable().
		AssertInvalidMessage("credential", "Unable to verify this passkey.")
}

func TestAPasskeyFromAnotherAddressIsRefused(t *testing.T) {
	client := newPasskeyClient(t)
	user := client.Create(factories.User)
	device := newAuthenticator(t)
	userHandle := registerPasskey(t, client, user, device)
	device.origin = "https://evil.example"

	logInWithPasskey(t, client, device, userHandle).
		AssertInvalidMessage("credential", "Passkeys can't be used from this address.")
}

func TestAPasskeyWorksOnEverySubdomainOfItsDomain(t *testing.T) {
	client := newPasskeyClient(t, laraveltest.Env(map[string]string{
		"APP_URL":         "https://music.example.com",
		"PASSKEYS_DOMAIN": "example.com",
	}))
	user := client.Create(factories.User)
	device := newAuthenticator(t)
	device.rpID = "example.com"
	device.origin = "https://music.example.com"
	userHandle := registerPasskey(t, client, user, device)

	device.origin = "https://koel.example.com"
	login := client.GetJSON("https://koel.example.com/api/me/passkey-login-options").AssertOK().JSON[map[string]any]()

	client.PostJSON("https://koel.example.com/api/me/passkey-login", map[string]any{
		"login_token": login["login_token"],
		"credential":  device.get(t, login["options"].(map[string]any), 1, userHandle),
	}).AssertOK()
}

func TestAnUnknownLoginTokenIsUnauthorized(t *testing.T) {
	client := newPasskeyClient(t)
	user := client.Create(factories.User)
	device := newAuthenticator(t)
	userHandle := registerPasskey(t, client, user, device)

	client.PostJSON("/api/me/passkey-login", map[string]any{
		"login_token": "unknown",
		"credential":  device.get(t, map[string]any{"challenge": "AAAA"}, 1, userHandle),
	}).AssertUnauthorized()
}

func TestAddingAPasskeyNeedsThePassword(t *testing.T) {
	client := newPasskeyClient(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/api/me/passkeys/registration-options", map[string]string{"password": "wrong"}).
		AssertInvalid("password")
}

func TestATwoFactorUserAlsoConfirmsWithACodeToAddAPasskey(t *testing.T) {
	client := newPasskeyClient(t)
	user := client.Create(factories.User.State(factories.WithTwoFactor(twoFactorSecret, "ABCD EFGH")))

	client.ActingAs(&user).PostJSON("/api/me/passkeys/registration-options", map[string]string{"password": factories.Password}).
		AssertInvalid("code")

	client.ActingAs(&user).
		PostJSON("/api/me/passkeys/registration-options", map[string]string{"password": factories.Password, "code": "ABCD EFGH"}).
		AssertOK()
}

func TestAPasskeyConfirmsWhoIsAddingAnother(t *testing.T) {
	client := newPasskeyClient(t)
	user := client.Create(factories.User)
	device := newAuthenticator(t)
	userHandle := registerPasskey(t, client, user, device)

	options := client.ActingAs(&user).GetJSON("/api/me/passkeys/confirmation-options").AssertOK().JSON[map[string]any]()

	client.ActingAs(&user).
		PostJSON("/api/me/passkeys/registration-options", map[string]any{"credential": device.get(t, options, 2, userHandle)}).
		AssertOK()
}

func TestPasskeysDoNotWorkAtAnIPAddress(t *testing.T) {
	client := newPasskeyClient(t, laraveltest.Env(map[string]string{"APP_URL": "https://192.168.1.10"}))

	client.GetJSON("/api/me/passkey-login-options").
		AssertInvalidMessage("credential", "Passkeys don't work at this address.")
}

func TestWhoMustConfirmBeforeAddingAPasskey(t *testing.T) {
	for name, scenario := range map[string]struct {
		provider, password *string
		hasPasskey         bool
		status             int
	}{
		"not an SSO user without a password": {provider: new("Google"), status: 200},
		"an SSO user with a password":        {provider: new("Google"), password: new(factories.PasswordHash), status: 422},
		"not a user whom a proxy logs in":    {provider: new("Reverse Proxy"), password: new(factories.PasswordHash), status: 200},
		"not a user without a password":      {status: 200},
		"a user with a passkey":              {provider: new("Google"), hasPasskey: true, status: 422},
	} {
		t.Run(name, func(t *testing.T) {
			client := newPasskeyClient(t)
			user := client.Create(factories.User, func(user *models.User) {
				user.Password = scenario.password
				user.SSOProvider = scenario.provider
				if scenario.provider != nil {
					user.SSOID = new(client.Faker().UUID())
				}
			})
			if scenario.hasPasskey {
				client.Create(factories.Passkey.For(&user, "user"))
			}

			client.ActingAs(&user).PostJSON("/api/me/passkeys/registration-options", map[string]any{}).
				AssertStatus(scenario.status)
		})
	}
}

func TestAPasskeyNeedsRegistrationOptionsFirst(t *testing.T) {
	client := newPasskeyClient(t)
	user := client.Create(factories.User)
	options := map[string]any{"challenge": "Y2hhbGxlbmdl"}

	client.ActingAs(&user).
		PostJSON("/api/me/passkeys", map[string]any{"name": "MacBook", "credential": newAuthenticator(t).create(t, options)}).
		AssertInvalidMessage("credential", "Passkey setup timed out. Please try again.")
}

func TestOnlyTheOwnerDeletesAPasskey(t *testing.T) {
	client := newPasskeyClient(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	passkey := client.Create(factories.Passkey.For(&owner, "user"))
	path := "/api/me/passkeys/" + big.NewInt(passkey.ID).String()

	client.ActingAs(&other).DeleteJSON(path).AssertForbidden()
	client.ActingAs(&owner).DeleteJSON(path).AssertNoContent()

	client.AssertModelMissing(&passkey)
}

func TestAddingAPasskeyIsOffInDemo(t *testing.T) {
	client := newPasskeyClient(t, laraveltest.Env(map[string]string{"KOEL_DEMO": "true"}))

	tests.LogIn(client).PostJSON("/api/me/passkeys/registration-options", map[string]string{"password": factories.Password}).
		AssertForbidden()
}
