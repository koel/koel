// Package login lets users in once they have proven who they are, and manages how they prove it.
package login

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/emailchange"
	"app/services/tokens"
	"app/services/twofactor"
	"app/support"
)

const (
	twoFactorPurpose = "two-factor login token"
	oneTimePurpose   = "one-time token"
)

// TwoFactorChallenge is what logging in with a password gives a user with two-factor login, instead of tokens.
type TwoFactorChallenge struct {
	TwoFactor  bool   `json:"two_factor"`
	LoginToken string `json:"login_token"`
}

// LogInViaCredentials returns nil when the email and password don't match a user.
func LogInViaCredentials(r *web.Request, email, password string) (any, error) {
	user, err := auth.Validate[models.User](r, email, password)
	if user == nil || err != nil {
		return nil, err
	}

	return LogInOrStartTwoFactorChallenge(r, *user)
}

// LogInOrStartTwoFactorChallenge gives tokens.Composite, or a TwoFactorChallenge.
func LogInOrStartTwoFactorChallenge(ctx context.Context, user models.User) (any, error) {
	if user.HasTwoFactorEnabled() {
		if err := checkLogin(ctx, user); err != nil {
			return nil, err
		}

		loginToken, err := issueLoginToken(ctx, twoFactorPurpose, 32, user, 5*time.Minute)

		return TwoFactorChallenge{TwoFactor: true, LoginToken: loginToken}, err
	}

	return LogIn(ctx, user)
}

// LogIn turns away a user whose account is about to be deleted, or whom services.Services.CheckLogin refuses.
func LogIn(ctx context.Context, user models.User) (tokens.Composite, error) {
	if user.IsPendingDeletion() {
		return tokens.Composite{}, &web.Error{Status: http.StatusUnauthorized}
	}

	if err := checkLogin(ctx, user); err != nil {
		return tokens.Composite{}, err
	}

	return tokens.CreateComposite(ctx, user)
}

func checkLogin(ctx context.Context, user models.User) error {
	check := services.From(ctx).CheckLogin
	if check == nil {
		return nil
	}

	return check(ctx, user)
}

// LogInViaTwoFactorChallenge returns nil when the login token is unknown or expired, or the code is wrong.
func LogInViaTwoFactorChallenge(ctx context.Context, loginToken, code string) (*tokens.Composite, error) {
	key := support.CacheKey(twoFactorPurpose, loginToken)

	encryptedID, _, err := cache.Get[string](ctx, key)
	if err != nil {
		return nil, err
	}

	user, err := userOfEncryptedID(ctx, encryptedID)
	if user == nil || err != nil {
		return nil, err
	}

	verified, err := twofactor.Verify(ctx, user, code)
	if !verified || err != nil {
		return nil, err
	}

	if err := cache.Forget(ctx, key); err != nil {
		return nil, err
	}

	composite, err := LogIn(ctx, *user)

	return &composite, err
}

func IssueOneTimeToken(ctx context.Context, user models.User) (string, error) {
	return issueLoginToken(ctx, oneTimePurpose, 24, user, 10*time.Minute)
}

// LogInViaOneTimeToken uses the token up, and returns nil for an unknown or expired one.
func LogInViaOneTimeToken(ctx context.Context, token string) (*tokens.Composite, error) {
	encryptedID, _, err := cache.Pull[string](ctx, support.CacheKey(oneTimePurpose, token))
	if err != nil {
		return nil, err
	}

	user, err := userOfEncryptedID(ctx, encryptedID)
	if user == nil || err != nil {
		return nil, err
	}

	composite, err := LogIn(ctx, *user)

	return &composite, err
}

// SendResetPasswordLink mails a link to Koel's own reset form, which carries the email and the token the
// framework's password broker issued.
func SendResetPasswordLink(r *web.Request, email string) error {
	return auth.SendResetLinkWith(r, email, func(ctx context.Context, user *models.User, link string) error {
		branded, err := mails.BrandedFor(ctx, *user)
		if err != nil {
			return err
		}

		parsedLink, err := url.Parse(link)
		if err != nil {
			return err
		}

		payload := base64.StdEncoding.EncodeToString([]byte(user.Email + "|" + path.Base(parsedLink.Path)))
		resetLink, err := services.MailLink[PasswordResetLink](ctx, "reset-password/"+payload, *user)
		if err != nil {
			return err
		}

		return mail.To(user.MailAddress()).Queue(ctx, mails.ResetPassword{
			Branded: branded,
			URL:     resetLink,
			Minutes: int(mails.ResetLinkLifetime.Minutes()),
		})
	})
}

// PasswordResetLink changes the link in a password reset mail, which starts as the path of the reset form.
type PasswordResetLink func(ctx context.Context, link string, user models.User) (string, error)

// PasswordResetLinks are Koel's own: client-url.
func PasswordResetLinks() support.NamedList[PasswordResetLink] {
	return support.NamedList[PasswordResetLink]{{Name: "client-url", Value: services.ClientLink}}
}

// ResetPassword returns false for an invalid or expired token. It also accepts the invitation of a user who hadn't,
// and logs the user out everywhere.
func ResetPassword(r *web.Request, email, password, token string) (bool, error) {
	user, err := auth.ResetPassword[models.User](r, email, token, password)
	if _, isRefused := errors.AsType[*web.InputError](err); isRefused {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	if user.IsProspect() {
		err := model.Update(r, user, map[string]any{"invitation_token": nil, "invitation_accepted_at": date.Now(r)})
		if err != nil {
			return false, err
		}
	}

	if err := tokens.DestroyAll(r, *user); err != nil {
		return false, err
	}

	if err := emailchange.Cancel(r, *user); err != nil {
		return false, err
	}

	mails.NotifyPasswordChanged(r, *user)

	return true, nil
}

func ChangePassword(ctx context.Context, user *models.User, password string) error {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	if err := model.Update(ctx, user, map[string]any{"password": hashed}); err != nil {
		return err
	}

	if err := emailchange.Cancel(ctx, *user); err != nil {
		return err
	}

	mails.NotifyPasswordChanged(ctx, *user)

	return nil
}

func issueLoginToken(ctx context.Context, purpose string, length int, user models.User, lifetime time.Duration) (string, error) {
	token := str.Random(length)

	encryptedID, err := crypt.EncryptString(ctx, strconv.FormatInt(user.ID, 10))
	if err != nil {
		return "", err
	}

	return token, cache.Put(ctx, support.CacheKey(purpose, token), encryptedID, lifetime)
}

func userOfEncryptedID(ctx context.Context, encryptedID string) (*models.User, error) {
	if encryptedID == "" {
		return nil, nil
	}

	plainID, err := crypt.DecryptString(ctx, encryptedID)
	if err != nil {
		return nil, nil
	}

	id, err := strconv.ParseInt(plainID, 10, 64)
	if err != nil {
		return nil, nil
	}

	return repositories.FindUser(ctx, id)
}
