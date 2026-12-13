package license

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
)

var errNotSerializedText = errors.New("license: the key isn't a string PHP serialized")

// encryptKey does what PHP's Crypt::encrypt does, which serializes the text first, as in s:3:"key";.
func encryptKey(ctx context.Context, key string) (string, error) {
	return crypt.EncryptString(ctx, fmt.Sprintf(`s:%d:"%s";`, len(key), key))
}

func decryptKey(ctx context.Context, encrypted string) (string, error) {
	serialized, err := crypt.DecryptString(ctx, encrypted)
	if err != nil {
		return "", err
	}

	_, text, hasPrefix := strings.Cut(serialized, `:"`)
	text, hasSuffix := strings.CutSuffix(text, `";`)
	if !strings.HasPrefix(serialized, "s:") || !hasPrefix || !hasSuffix {
		return "", errNotSerializedText
	}

	return text, nil
}

// hashOfKey is the hash PHP Koel finds a license by, so a key activated again updates its row.
func hashOfKey(ctx context.Context, key string) string {
	sum := sha1.Sum([]byte(key + config.From(ctx).App.Key))

	return hex.EncodeToString(sum[:])
}
