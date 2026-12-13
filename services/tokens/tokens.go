// Package tokens issues and checks Laravel Sanctum tokens, so tokens PHP Koel issued keep working and the other way
// round.
package tokens

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
	"app/repositories"
	"app/support"
	"app/values"
)

const (
	name = "Koel"

	EveryAbility = "*"
	AudioAbility = "audio"
)

// Composite is a full API token, and one that only plays audio, for audio elements that can't send headers.
type Composite struct {
	Token      string `json:"token"`
	AudioToken string `json:"audio-token"`
}

// Issue creates a token with the abilities and returns it as its owner sees it once: `id|secret`.
func Issue(ctx context.Context, user models.User, abilities ...string) (string, error) {
	entropy := str.Random(40)
	secret := fmt.Sprintf("%s%08x", entropy, crc32.ChecksumIEEE([]byte(entropy)))

	token := models.PersonalAccessToken{
		TokenableType: user.MorphName(),
		TokenableID:   user.ID,
		Name:          name,
		Token:         hashOf(secret),
		Abilities:     &values.Lenient[[]string]{V: abilities},
	}
	if err := model.Create(ctx, &token); err != nil {
		return "", err
	}

	return strconv.FormatInt(token.ID, 10) + "|" + secret, nil
}

// Find finds a token by its plain text, `id|secret` or a bare secret.
func Find(ctx context.Context, plainText string) (*models.PersonalAccessToken, error) {
	id, secret, hasID := strings.Cut(plainText, "|")
	if !hasID {
		return repositories.FindPersonalAccessTokenByHash(ctx, hashOf(plainText))
	}

	tokenID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, nil
	}

	token, err := repositories.FindPersonalAccessToken(ctx, tokenID)
	if token == nil || err != nil {
		return nil, err
	}

	if subtle.ConstantTimeCompare([]byte(token.Token), []byte(hashOf(secret))) != 1 {
		return nil, nil
	}

	return token, nil
}

// UserWithAbility is the owner of a live token with the ability, or nil. The token is marked used.
func UserWithAbility(ctx context.Context, plainText, ability string) (*models.User, error) {
	token, err := Find(ctx, plainText)
	if token == nil || err != nil {
		return nil, err
	}

	if token.IsExpired(date.Now(ctx)) || !token.Can(ability) {
		return nil, nil
	}

	user, err := repositories.FindUser(ctx, token.TokenableID)
	if user == nil || err != nil {
		return nil, err
	}

	return user, markUsed(ctx, token)
}

// markUsed spares the database a write per request: a token used within the last minute isn't written again.
func markUsed(ctx context.Context, token *models.PersonalAccessToken) error {
	now := date.Now(ctx)
	if token.LastUsedAt != nil && token.LastUsedAt.After(now.Add(-time.Minute)) {
		return nil
	}

	return model.Update(ctx, token, map[string]any{"last_used_at": now})
}

func CreateComposite(ctx context.Context, user models.User) (Composite, error) {
	apiToken, err := Issue(ctx, user, EveryAbility)
	if err != nil {
		return Composite{}, err
	}

	audioToken, err := Issue(ctx, user, AudioAbility)
	if err != nil {
		return Composite{}, err
	}

	composite := Composite{Token: apiToken, AudioToken: audioToken}

	return composite, cache.Put(ctx, compositeKey(apiToken), audioToken, support.Forever)
}

// DeleteComposite deletes the API token and the audio token created with it.
func DeleteComposite(ctx context.Context, apiToken string) error {
	audioToken, paired, err := cache.Pull[string](ctx, compositeKey(apiToken))
	if err != nil {
		return err
	}

	if paired {
		if err := DeleteByPlainText(ctx, audioToken); err != nil {
			return err
		}
	}

	return DeleteByPlainText(ctx, apiToken)
}

func DeleteByPlainText(ctx context.Context, plainText string) error {
	token, err := Find(ctx, plainText)
	if token == nil || err != nil {
		return err
	}

	return model.Delete(ctx, token)
}

func DestroyAll(ctx context.Context, user models.User) error {
	_, err := model.Related[models.PersonalAccessToken](&user, "tokens").Delete(ctx)

	return err
}

// DestroyOtherSessions deletes every token of the user but the API token in use and the audio token created with it.
func DestroyOtherSessions(ctx context.Context, user models.User, currentAPIToken string) error {
	current := []string{currentAPIToken}

	audioToken, paired, err := cache.Get[string](ctx, compositeKey(currentAPIToken))
	if err != nil {
		return err
	}

	if paired {
		current = append(current, audioToken)
	}

	var keptIDs []int64
	for _, plainText := range current {
		token, err := Find(ctx, plainText)
		if err != nil {
			return err
		}

		if token != nil {
			keptIDs = append(keptIDs, token.ID)
		}
	}

	_, err = model.Related[models.PersonalAccessToken](&user, "tokens").
		When(len(keptIDs) > 0, func(tokens *model.Builder[models.PersonalAccessToken]) *model.Builder[models.PersonalAccessToken] {
			return tokens.WhereNotIn("id", keptIDs)
		}).
		Delete(ctx)

	return err
}

// RefreshAPIToken replaces the API token in use with a new one, which keeps the audio token paired with it. It
// returns "" for an unknown token.
func RefreshAPIToken(ctx context.Context, currentAPIToken string) (string, error) {
	current, err := Find(ctx, currentAPIToken)
	if current == nil || err != nil {
		return "", err
	}

	owner, err := repositories.FindUser(ctx, current.TokenableID)
	if owner == nil || err != nil {
		return "", err
	}

	newToken, err := Issue(ctx, *owner, EveryAbility)
	if err != nil {
		return "", err
	}

	audioToken, paired, err := cache.Pull[string](ctx, compositeKey(currentAPIToken))
	if err != nil {
		return "", err
	}

	if paired {
		if err := cache.Put(ctx, compositeKey(newToken), audioToken, support.Forever); err != nil {
			return "", err
		}
	}

	return newToken, model.Delete(ctx, current)
}

// compositeKey is where PHP Koel keeps an API token's audio token.
func compositeKey(apiToken string) string {
	return "app.composite-tokens." + apiToken
}

func hashOf(secret string) string {
	sum := sha256.Sum256([]byte(secret))

	return hex.EncodeToString(sum[:])
}
