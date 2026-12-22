package subsonic

import (
	"cmp"
	"context"
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"strings"

	"go.laravel.com/rate"

	"app/models"
	"app/repositories"
	"app/support"
)

// Wrong API keys count together for everyone behind an IP address, so they get more room.
var (
	wrongKeysPerUsername  = rate.PerMinute(10)
	wrongKeysPerIPAddress = rate.PerMinute(60)
)

// Credentials are an API key, or a username with either a token and its salt or a password. Both stand for the API
// key too, never for the password of the user's account.
type Credentials struct {
	APIKey   string
	Username string
	Token    string
	Salt     string
	Password string
}

// Authenticate uses the first kind of credentials given. Only wrong ones are limited, so a device with an old key
// doesn't lock out the others behind its IP address.
func Authenticate(ctx context.Context, credentials Credentials, network string) (*models.User, error) {
	if !credentials.areComplete() {
		return nil, ErrMissingParameter
	}

	user, err := credentials.findUser(ctx)
	if err != nil {
		return nil, err
	}

	if user == nil || user.IsPendingDeletion() {
		return nil, credentials.refuse(ctx, network)
	}

	return user, nil
}

func (credentials Credentials) refuse(ctx context.Context, network string) error {
	username, limit := strings.ToLower(credentials.Username), wrongKeysPerUsername
	if credentials.APIKey != "" {
		username, limit = "", wrongKeysPerIPAddress
	}

	key := support.CacheKey("failed Subsonic sign-ins", username, network)
	_, err := rate.Attempt(ctx, key, limit)

	return cmp.Or(err, error(ErrInvalidCredentials))
}

func (credentials Credentials) areComplete() bool {
	switch {
	case credentials.APIKey != "":
		return true
	case credentials.Username == "":
		return false
	case credentials.Token != "":
		return credentials.Salt != ""
	default:
		return credentials.Password != ""
	}
}

func (credentials Credentials) findUser(ctx context.Context) (*models.User, error) {
	if credentials.APIKey != "" {
		return repositories.FindUserBySubsonicAPIKeyHash(ctx, models.HashSubsonicAPIKey(ctx, credentials.APIKey))
	}

	user, err := repositories.FindUserByEmail(ctx, credentials.Username)
	if user == nil || err != nil || !credentials.match(*user) {
		return nil, err
	}

	return user, nil
}

func (credentials Credentials) match(user models.User) bool {
	if user.SubsonicAPIKey == nil || user.SubsonicAPIKey.Value == "" {
		return false
	}

	expected, given := user.SubsonicAPIKey.Value, decodePassword(credentials.Password)
	if credentials.Token != "" {
		token := md5.Sum([]byte(expected + credentials.Salt))
		expected, given = hex.EncodeToString(token[:]), strings.ToLower(credentials.Token)
	}

	return subtle.ConstantTimeCompare([]byte(expected), []byte(given)) == 1
}

// decodePassword is empty for a password that isn't valid hex after its "enc:" prefix.
func decodePassword(password string) string {
	encoded, isEncoded := strings.CutPrefix(password, "enc:")
	if !isEncoded {
		return password
	}

	decoded, err := hex.DecodeString(encoded)
	if err != nil {
		return ""
	}

	return string(decoded)
}
