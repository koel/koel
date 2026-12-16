// Package twofactor runs TOTP two-factor login with recovery codes, stored as PHP Koel stores them.
package twofactor

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/str"

	"app/mails"
	"app/models"
)

const recoveryCodeCount = 8

var codeAttemptLimit = rate.PerHour(5)

// Enroll starts enrollment with a new secret and returns its otpauth:// URI for authenticator apps.
func Enroll(ctx context.Context, user *models.User) (string, error) {
	key, err := totp.Generate(totp.GenerateOpts{Issuer: config.From(ctx).App.Name, AccountName: user.Email})
	if err != nil {
		return "", err
	}

	err = model.Update(ctx, user, map[string]any{
		"two_factor_secret":         crypt.NewEncrypted(key.Secret()),
		"two_factor_confirmed_at":   nil,
		"two_factor_recovery_codes": nil,
	})
	if err != nil {
		return "", err
	}

	return key.String(), nil
}

// GenerateRecoveryCodes makes codes like `ABCD EFGH …`.
func GenerateRecoveryCodes() []string {
	codes := make([]string, recoveryCodeCount)
	for i := range codes {
		codes[i] = groupInFours(strings.ToUpper(str.Random(32)))
	}

	return codes
}

func RegenerateRecoveryCodes(ctx context.Context, user *models.User) ([]string, error) {
	codes := GenerateRecoveryCodes()

	return codes, model.Update(ctx, user, map[string]any{"two_factor_recovery_codes": crypt.NewEncrypted(codes)})
}

func Confirm(ctx context.Context, user *models.User, recoveryCodes []string) error {
	err := model.Update(ctx, user, map[string]any{
		"two_factor_recovery_codes": crypt.NewEncrypted(recoveryCodes),
		"two_factor_confirmed_at":   date.Now(ctx),
	})
	if err != nil {
		return err
	}

	mails.NotifyTwoFactorEnabled(ctx, *user)

	return nil
}

// Verify accepts a current code from the user's authenticator, or one of their recovery codes, which is then used
// up. A user who has tried too many codes gets a *rate.TooManyAttemptsError until the limit lets them try again, and a
// right code resets their count.
func Verify(ctx context.Context, user *models.User, code string) (bool, error) {
	attemptsKey := "two-factor codes:" + strconv.FormatInt(user.ID, 10)
	if _, err := rate.Attempt(ctx, attemptsKey, codeAttemptLimit); err != nil {
		return false, err
	}

	verified, err := matchesCode(ctx, user, code)
	if !verified || err != nil {
		return verified, err
	}

	return true, rate.Clear(ctx, attemptsKey)
}

func matchesCode(ctx context.Context, user *models.User, code string) (bool, error) {
	if user.TwoFactorSecret != nil {
		valid, _ := totp.ValidateCustom(code, user.TwoFactorSecret.Value, date.Now(ctx), totp.ValidateOpts{
			Period:    30,
			Skew:      1,
			Digits:    otp.DigitsSix,
			Algorithm: otp.AlgorithmSHA1,
		})
		if valid {
			return true, nil
		}
	}

	return consumeRecoveryCode(ctx, user, code)
}

func Disable(ctx context.Context, user *models.User) error {
	err := model.Update(ctx, user, map[string]any{
		"two_factor_secret":         nil,
		"two_factor_recovery_codes": nil,
		"two_factor_confirmed_at":   nil,
	})
	if err != nil {
		return err
	}

	mails.NotifyTwoFactorDisabled(ctx, *user)

	return nil
}

func consumeRecoveryCode(ctx context.Context, user *models.User, code string) (bool, error) {
	if user.TwoFactorRecoveryCodes == nil {
		return false, nil
	}

	normalized := groupInFours(strings.Join(strings.Fields(code), ""))
	codes := user.TwoFactorRecoveryCodes.Value

	index := slices.Index(codes, normalized)
	if index < 0 {
		return false, nil
	}

	remaining := slices.Delete(slices.Clone(codes), index, index+1)

	return true, model.Update(ctx, user, map[string]any{"two_factor_recovery_codes": crypt.NewEncrypted(remaining)})
}

func groupInFours(value string) string {
	runes := []rune(value)
	groups := make([]string, 0, (len(runes)+3)/4)

	for chunk := range slices.Chunk(runes, 4) {
		groups = append(groups, string(chunk))
	}

	return strings.Join(groups, " ")
}
