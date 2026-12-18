// Package emailchange moves a user to a new email address once they confirm it from that address.
package emailchange

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/repositories"
	"app/services"
	"app/support"
)

const (
	linkLifetime = 24 * time.Hour
	apiPrefix    = "/api/"
)

var (
	ErrOutdated error = &web.Error{Status: http.StatusForbidden}
	ErrTaken    error = &web.Error{Status: http.StatusConflict}
)

// Confirmation is what the signed link says.
type Confirmation struct {
	NewEmail                string
	CurrentEmailFingerprint string
	Token                   string
}

func NeedsConfirmation(ctx context.Context, user models.User, newEmail string) bool {
	return newEmail != user.Email && !user.IsManagedBySSO() && mails.MailerConfigured(ctx)
}

// Request mails the new address a signed link that works for a day, and tells the current address about it. Only
// the latest request's link works.
func Request(ctx context.Context, user models.User, newEmail string) error {
	token := str.Random(32)
	if err := cache.Put(ctx, latestRequestKey(user), token, linkLifetime); err != nil {
		return err
	}

	link, err := confirmationURL(ctx, user, newEmail, token)
	if err != nil {
		return err
	}

	branded, err := mails.BrandedFor(ctx, user)
	if err != nil {
		return err
	}

	confirmation := mails.ConfirmEmailChange{Branded: branded, NewEmail: newEmail, URL: link}
	if err := mail.To(mail.Address{Email: newEmail}).Queue(ctx, confirmation); err != nil {
		return err
	}

	return mail.To(user.MailAddress()).Queue(ctx, mails.EmailChangeRequested{Branded: branded, NewEmail: newEmail})
}

// confirmationURL points at the client, which posts the signed API path encoded in it back.
func confirmationURL(ctx context.Context, user models.User, newEmail, token string) (string, error) {
	signed, err := support.PathSigner(ctx).TemporarySignedURLUntil(
		apiPrefix+"email-change/confirm/"+*user.PublicID,
		date.Now(ctx).Add(linkLifetime),
		url.Values{"email": {newEmail}, "current": {fingerprint(user.Email)}, "token": {token}},
	)
	if err != nil {
		return "", err
	}

	path := base64.StdEncoding.EncodeToString([]byte(strings.TrimPrefix(signed, apiPrefix)))

	return services.MailLink[Link](ctx, "email-change/"+path, user)
}

// Link changes the link that confirms a new email address, which starts as the path of the page that confirms it.
type Link func(ctx context.Context, link string, user models.User) (string, error)

// Links are Koel's own: client-url.
func Links() support.NamedList[Link] {
	return support.NamedList[Link]{{Name: "client-url", Value: services.ClientLink}}
}

// Cancel makes the link of a pending request useless.
func Cancel(ctx context.Context, user models.User) error {
	return cache.Forget(ctx, latestRequestKey(user))
}

// VerifySignature also turns away a link older than a day.
func VerifySignature(ctx context.Context, link *url.URL) error {
	err := support.PathSigner(ctx).Verify(link)

	switch {
	case errors.Is(err, urls.ErrExpired):
		return &web.Error{Status: http.StatusForbidden, Message: "This link has expired.", Err: err}
	case errors.Is(err, urls.ErrInvalidSignature):
		return &web.Error{Status: http.StatusForbidden, Message: "Invalid signature.", Err: err}
	default:
		return err
	}
}

// Confirm gives ErrOutdated when the user has asked for another change, or changed the address, since.
func Confirm(ctx context.Context, user *models.User, confirmation Confirmation) error {
	if user.IsManagedBySSO() || user.IsPendingDeletion() {
		return ErrOutdated
	}

	latestToken, _, err := cache.Get[string](ctx, latestRequestKey(*user))
	if err != nil {
		return err
	}

	if !areSame(latestToken, confirmation.Token) ||
		!areSame(fingerprint(user.Email), confirmation.CurrentEmailFingerprint) {
		return ErrOutdated
	}

	holder, err := repositories.FindUserByEmail(ctx, confirmation.NewEmail)
	if err != nil {
		return err
	}

	if holder != nil && holder.ID != user.ID {
		return ErrTaken
	}

	err = model.Update(ctx, user, db.Values{"email": confirmation.NewEmail})
	if db.IsUniqueViolation(err) {
		return ErrTaken
	}

	if err != nil {
		return err
	}

	return Cancel(ctx, *user)
}

func latestRequestKey(user models.User) string {
	return support.CacheKey("latest email change request", strconv.FormatInt(user.ID, 10))
}

func fingerprint(email string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(email)))

	return hex.EncodeToString(sum[:])
}

func areSame(first, second string) bool {
	return first != "" && subtle.ConstantTimeCompare([]byte(first), []byte(second)) == 1
}
