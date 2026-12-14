// Package passkeys runs WebAuthn ceremonies and keeps passkeys in laravel/passkeys' format, so PHP Koel and this
// port share them.
package passkeys

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services"
	"app/services/twofactor"
	"app/support"
	"app/values"
)

const (
	ceremonyTTL = 300 * time.Second

	loginState        = "passkey login state"
	confirmationState = "passkey confirmation state"
	registrationState = "passkey registration state"

	useRejectedMessage      = "Passkeys can't be used from this address."
	notRecognizedMessage    = "Passkey not recognized. It may have been removed from your account."
	unverifiableMessage     = "Unable to verify this passkey."
	addressRejectedMessage  = "Passkeys don't work at this address."
	unregistrableMessage    = "Unable to register this passkey."
	reverseProxySSOProvider = "Reverse Proxy"
)

// LoginOptions is what the browser needs to log in with a passkey, and the token that ties the answer to it.
type LoginOptions struct {
	Options    protocol.PublicKeyCredentialRequestOptions `json:"options"`
	LoginToken string                                     `json:"login_token"`
}

func GenerateLoginOptions(ctx context.Context, party RelyingParty) (LoginOptions, error) {
	webAuthn, err := party.webAuthn()
	if err != nil {
		return LoginOptions{}, err
	}

	assertion, session, err := webAuthn.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return LoginOptions{}, err
	}

	loginToken := str.Random(32)

	return LoginOptions{Options: assertion.Response, LoginToken: loginToken},
		cache.Put(ctx, support.CacheKey(loginState, loginToken), session, ceremonyTTL)
}

// VerifyLogin returns the user the passkey belongs to, or nil when the login token is unknown or expired.
func VerifyLogin(ctx context.Context, party RelyingParty, loginToken string, rawCredential []byte) (*models.User, error) {
	session, found, err := cache.Pull[webauthn.SessionData](ctx, support.CacheKey(loginState, loginToken))
	if !found || err != nil {
		return nil, err
	}

	assertion, err := parseAssertion(party, rawCredential)
	if err != nil {
		return nil, err
	}

	passkey, err := verifyPasskey(ctx, party, assertion, session, nil)
	if err != nil {
		return nil, err
	}

	return repositories.FindUser(ctx, passkey.UserID)
}

func GenerateConfirmationOptions(ctx context.Context, party RelyingParty, user models.User) (protocol.PublicKeyCredentialRequestOptions, error) {
	webAuthn, err := party.webAuthn()
	if err != nil {
		return protocol.PublicKeyCredentialRequestOptions{}, err
	}

	owner, err := webAuthnUserOf(ctx, user, nil)
	if err != nil {
		return protocol.PublicKeyCredentialRequestOptions{}, err
	}

	assertion, session, err := webAuthn.BeginLogin(owner, webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return protocol.PublicKeyCredentialRequestOptions{}, err
	}

	return assertion.Response, cache.Put(ctx, userStateKey(confirmationState, user), session, ceremonyTTL)
}

func ConfirmIdentityWithPasskey(ctx context.Context, party RelyingParty, user models.User, rawCredential []byte) error {
	session, found, err := cache.Pull[webauthn.SessionData](ctx, userStateKey(confirmationState, user))
	if err != nil {
		return err
	}

	if !found {
		return invalid("Passkey check timed out. Please try again.")
	}

	assertion, err := parseAssertion(party, rawCredential)
	if err != nil {
		return err
	}

	_, err = verifyPasskey(ctx, party, assertion, session, &user)

	return err
}

// ConfirmIdentityWithPassword asks for the password, and the two-factor code of a user who has two-factor login. A
// user with neither a password of their own nor a passkey has nothing to confirm with.
func ConfirmIdentityWithPassword(ctx context.Context, user *models.User, password, code *string) error {
	nothingToConfirmWith, err := hasNothingToConfirmWith(ctx, *user)
	if nothingToConfirmWith || err != nil {
		return err
	}

	if password == nil || !user.HasPassword() || !hash.Check(*password, user.AuthPassword()) {
		return inputError("password", "Wrong password.")
	}

	if !user.HasTwoFactorEnabled() {
		return nil
	}

	if code != nil {
		verified, err := twofactor.Verify(ctx, user, *code)
		if verified || err != nil {
			return err
		}
	}

	return inputError("code", "Wrong two-factor code.")
}

func GenerateRegistrationOptions(ctx context.Context, party RelyingParty, user models.User) (protocol.PublicKeyCredentialCreationOptions, error) {
	webAuthn, err := party.webAuthn()
	if err != nil {
		return protocol.PublicKeyCredentialCreationOptions{}, err
	}

	owner, err := webAuthnUserOf(ctx, user, nil)
	if err != nil {
		return protocol.PublicKeyCredentialCreationOptions{}, err
	}

	creation, session, err := webAuthn.BeginRegistration(owner,
		webauthn.WithConveyancePreference(protocol.PreferNoAttestation),
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			RequireResidentKey: protocol.ResidentKeyRequired(),
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			UserVerification:   protocol.VerificationRequired,
		}),
		webauthn.WithExclusions(webauthn.Credentials(owner.credentials).CredentialDescriptors()),
		webauthn.WithCredentialParameters([]protocol.CredentialParameter{
			{Type: protocol.PublicKeyCredentialType, Algorithm: -7},
			{Type: protocol.PublicKeyCredentialType, Algorithm: -257},
		}),
	)
	if err != nil {
		return protocol.PublicKeyCredentialCreationOptions{}, err
	}

	return creation.Response, cache.Put(ctx, userStateKey(registrationState, user), session, ceremonyTTL)
}

func RegisterPasskey(ctx context.Context, party RelyingParty, user models.User, name string, rawCredential []byte) (models.Passkey, error) {
	session, found, err := cache.Pull[webauthn.SessionData](ctx, userStateKey(registrationState, user))
	if err != nil {
		return models.Passkey{}, err
	}

	if !found {
		return models.Passkey{}, invalid("Passkey setup timed out. Please try again.")
	}

	creation, err := protocol.ParseCredentialCreationResponseBytes(rawCredential)
	if err != nil {
		return models.Passkey{}, invalid(unregistrableMessage)
	}

	if !party.AllowsOrigin(creation.Response.CollectedClientData.Origin) {
		return models.Passkey{}, invalid("Passkeys can't be added from this address.")
	}

	webAuthn, err := party.webAuthn()
	if err != nil {
		return models.Passkey{}, err
	}

	owner, err := webAuthnUserOf(ctx, user, nil)
	if err != nil {
		return models.Passkey{}, err
	}

	credential, err := webAuthn.CreateCredential(owner, session, creation)
	if err != nil {
		return models.Passkey{}, invalid(unregistrableMessage)
	}

	credentialID := encode(credential.ID)

	existing, err := repositories.FindPasskeyByCredentialID(ctx, credentialID)
	if err != nil {
		return models.Passkey{}, err
	}

	if existing != nil {
		return models.Passkey{}, invalid(unregistrableMessage)
	}

	passkey := models.Passkey{
		UserID:       user.ID,
		Name:         name,
		CredentialID: credentialID,
		Credential:   values.Lenient[values.CredentialRecord]{V: recordOf(*credential, owner.handle)},
	}

	return passkey, model.Create(ctx, &passkey)
}

func DeletePasskey(ctx context.Context, passkey models.Passkey) error {
	return model.Delete(ctx, &passkey)
}

func parseAssertion(party RelyingParty, rawCredential []byte) (*protocol.ParsedCredentialAssertionData, error) {
	assertion, err := protocol.ParseCredentialRequestResponseBytes(rawCredential)
	if err != nil {
		return nil, invalid(unverifiableMessage)
	}

	if !party.AllowsOrigin(assertion.Response.CollectedClientData.Origin) {
		return nil, invalid(useRejectedMessage)
	}

	return assertion, nil
}

// verifyPasskey refuses a signature counter that didn't go up, as a cloned authenticator's would, and stores the new one.
func verifyPasskey(
	ctx context.Context,
	party RelyingParty,
	assertion *protocol.ParsedCredentialAssertionData,
	session webauthn.SessionData,
	expectedUser *models.User,
) (*models.Passkey, error) {
	passkey, err := repositories.FindPasskeyByCredentialID(ctx, encode(assertion.RawID))
	if err != nil {
		return nil, err
	}

	if passkey == nil || expectedUser != nil && expectedUser.ID != passkey.UserID {
		return nil, invalid(notRecognizedMessage)
	}

	record := passkey.Credential.V
	storedHandle, ok := decode(record.UserHandle)
	if !ok || len(assertion.Response.UserHandle) > 0 && !bytes.Equal(storedHandle, assertion.Response.UserHandle) {
		return nil, invalid(unverifiableMessage)
	}

	webAuthn, err := party.webAuthn()
	if err != nil {
		return nil, err
	}

	verified, err := validate(ctx, webAuthn, assertion, session, *passkey, expectedUser)
	if err != nil || verified.Authenticator.CloneWarning {
		return nil, invalid(unverifiableMessage)
	}

	record.Counter = max(record.Counter, verified.Authenticator.SignCount)
	record.BackupEligible = &verified.Flags.BackupEligible
	record.BackupStatus = &verified.Flags.BackupState

	err = model.Update(ctx, passkey, map[string]any{
		"credential":   values.Lenient[values.CredentialRecord]{V: record},
		"last_used_at": date.Now(ctx),
	})

	return passkey, err
}

// validate checks a login against the passkey alone, and a confirmation against every passkey of the user, as the
// ceremony began with them.
func validate(
	ctx context.Context,
	webAuthn *webauthn.WebAuthn,
	assertion *protocol.ParsedCredentialAssertionData,
	session webauthn.SessionData,
	passkey models.Passkey,
	expectedUser *models.User,
) (*webauthn.Credential, error) {
	if expectedUser != nil {
		owner, err := webAuthnUserOf(ctx, *expectedUser, assertion)
		if err != nil {
			return nil, err
		}

		return webAuthn.ValidateLogin(owner, session, assertion)
	}

	credential, ok := credentialOf(passkey.Credential.V, assertion)
	if !ok {
		return nil, protocol.ErrBadRequest
	}

	handle, _ := decode(passkey.Credential.V.UserHandle)
	owner := webAuthnUser{handle: handle, credentials: []webauthn.Credential{credential}}

	return webAuthn.ValidateDiscoverableLogin(
		func([]byte, []byte) (webauthn.User, error) { return owner, nil },
		session,
		assertion,
	)
}

func webAuthnUserOf(ctx context.Context, user models.User, assertion *protocol.ParsedCredentialAssertionData) (webAuthnUser, error) {
	passkeys, err := repositories.GetPasskeysOfUser(ctx, user)
	if err != nil {
		return webAuthnUser{}, err
	}

	owner := webAuthnUser{handle: UserHandle(ctx, user), name: user.Email, displayName: user.Name}
	if owner.displayName == "" {
		owner.displayName = user.Email
	}

	for _, passkey := range passkeys {
		if credential, ok := credentialOf(passkey.Credential.V, assertion); ok {
			owner.credentials = append(owner.credentials, credential)
		}
	}

	return owner, nil
}

// UserHandle is laravel/passkeys' getPasskeyUserHandle: a stable handle that reveals nothing about the user.
func UserHandle(ctx context.Context, user models.User) []byte {
	secret := services.From(ctx).Passkeys.UserHandleSecret
	if secret == "" {
		secret = config.From(ctx).App.Key
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("users|" + strconv.FormatInt(user.ID, 10)))

	return mac.Sum(nil)
}

// credentialOf reads a stored record. A record that isn't backup eligible yet becomes so when the assertion says
// its authenticator now syncs it.
func credentialOf(record values.CredentialRecord, assertion *protocol.ParsedCredentialAssertionData) (webauthn.Credential, bool) {
	id, idOK := decode(record.PublicKeyCredentialID)
	publicKey, keyOK := decode(record.CredentialPublicKey)
	if !idOK || !keyOK {
		return webauthn.Credential{}, false
	}

	credential := webauthn.Credential{
		ID:              id,
		PublicKey:       publicKey,
		AttestationType: record.AttestationType,
		Flags: webauthn.CredentialFlags{
			UserPresent:    true,
			UserVerified:   record.UVInitialized == nil || *record.UVInitialized,
			BackupEligible: record.BackupEligible != nil && *record.BackupEligible,
			BackupState:    record.BackupStatus != nil && *record.BackupStatus,
		},
		Authenticator: webauthn.Authenticator{SignCount: record.Counter},
	}

	for _, transport := range record.Transports {
		credential.Transport = append(credential.Transport, protocol.AuthenticatorTransport(transport))
	}

	if aaguid, err := uuid.Parse(record.AAGUID); err == nil {
		credential.Authenticator.AAGUID = aaguid[:]
	}

	if assertion != nil && bytes.Equal(id, assertion.RawID) && assertion.Response.AuthenticatorData.Flags.HasBackupEligible() {
		credential.Flags.BackupEligible = true
	}

	return credential, true
}

func recordOf(credential webauthn.Credential, userHandle []byte) values.CredentialRecord {
	transports := make([]string, 0, len(credential.Transport))
	for _, transport := range credential.Transport {
		transports = append(transports, string(transport))
	}

	aaguid := uuid.Nil.String()
	if parsed, err := uuid.FromBytes(credential.Authenticator.AAGUID); err == nil {
		aaguid = parsed.String()
	}

	return values.CredentialRecord{
		PublicKeyCredentialID: encode(credential.ID),
		Type:                  string(protocol.PublicKeyCredentialType),
		Transports:            transports,
		AttestationType:       "none",
		TrustPath:             []byte("[]"),
		AAGUID:                aaguid,
		CredentialPublicKey:   encode(credential.PublicKey),
		UserHandle:            encode(userHandle),
		Counter:               credential.Authenticator.SignCount,
		BackupEligible:        &credential.Flags.BackupEligible,
		BackupStatus:          &credential.Flags.BackupState,
		UVInitialized:         &credential.Flags.UserVerified,
	}
}

func hasNothingToConfirmWith(ctx context.Context, user models.User) (bool, error) {
	hasNoPassword := user.SSOProvider != nil && *user.SSOProvider == reverseProxySSOProvider || !user.HasPassword()
	if !hasNoPassword {
		return false, nil
	}

	hasPasskeys, err := repositories.UserHasPasskeys(ctx, user)

	return !hasPasskeys, err
}

func userStateKey(purpose string, user models.User) string {
	return support.CacheKey(purpose, strconv.FormatInt(user.ID, 10))
}

func invalid(message string) error {
	return inputError("credential", message)
}

func inputError(field, message string) error {
	var fields validation.Errors
	fields.Add(field, message)

	return &web.InputError{Fields: fields}
}

func encode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

// decode reads any base64, padded or not, as webauthn-lib does.
func decode(value string) ([]byte, bool) {
	if data, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(value, "=")); err == nil {
		return data, true
	}

	data, err := base64.StdEncoding.DecodeString(value)

	return data, err == nil
}

type webAuthnUser struct {
	handle      []byte
	name        string
	displayName string
	credentials []webauthn.Credential
}

func (user webAuthnUser) WebAuthnID() []byte                         { return user.handle }
func (user webAuthnUser) WebAuthnName() string                       { return user.name }
func (user webAuthnUser) WebAuthnDisplayName() string                { return user.displayName }
func (user webAuthnUser) WebAuthnCredentials() []webauthn.Credential { return user.credentials }
