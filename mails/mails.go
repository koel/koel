// Package mails holds the emails Koel sends.
package mails

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/mail"

	"app/models"
	"app/services"
	"app/services/settings"
)

// ResetLinkLifetime is how long the framework's password broker keeps a reset link working.
const ResetLinkLifetime = time.Hour

// Branded is what every email shows: whom it greets, and the name and address of the brand it comes from.
type Branded struct {
	UserName string
	Brand    string
	HomeURL  string
}

type ResetPassword struct {
	Branded
	URL     string
	Minutes int
}

func (m ResetPassword) Build(context.Context) mail.Message {
	return mail.Message{Subject: "Reset your " + m.Brand + " password", View: "mails.reset-password", Data: m}
}

type PasswordChanged struct{ Branded }

func (m PasswordChanged) Build(context.Context) mail.Message {
	return mail.Message{Subject: "Your password was changed", View: "mails.password-changed", Data: m}
}

type TwoFactorEnabled struct{ Branded }

func (m TwoFactorEnabled) Build(context.Context) mail.Message {
	return mail.Message{Subject: "Two-factor authentication was turned on", View: "mails.two-factor-enabled", Data: m}
}

type TwoFactorDisabled struct{ Branded }

func (m TwoFactorDisabled) Build(context.Context) mail.Message {
	return mail.Message{Subject: "Two-factor authentication was turned off", View: "mails.two-factor-disabled", Data: m}
}

type ConfirmEmailChange struct {
	Branded
	NewEmail string
	URL      string
}

func (m ConfirmEmailChange) Build(context.Context) mail.Message {
	return mail.Message{Subject: "Confirm your new email address", View: "mails.confirm-email-change", Data: m}
}

type EmailChangeRequested struct {
	Branded
	NewEmail string
}

func (m EmailChangeRequested) Build(context.Context) mail.Message {
	return mail.Message{Subject: "Your email address is being changed", View: "mails.email-change-requested", Data: m}
}

type EmailChanged struct {
	Branded
	PreviousEmail string
	NewEmail      string
}

func (m EmailChanged) Build(context.Context) mail.Message {
	return mail.Message{Subject: "Your email address was changed", View: "mails.email-changed", Data: m}
}

// UserInvite greets no one by name, as Koel doesn't know the invitee's yet.
type UserInvite struct {
	Branded
	InviterName string
	URL         string
}

func (m UserInvite) Build(context.Context) mail.Message {
	return mail.Message{Subject: "Invitation to join " + m.Brand, View: "mails.user-invite", Data: m}
}

// BrandedFor greets the user under the name of their organization's brand on Koel Plus, and the app's name
// otherwise.
func BrandedFor(ctx context.Context, user models.User) (Branded, error) {
	branding, err := settings.BrandingOf(ctx, user.OrganizationID)

	return Branded{UserName: user.Name, Brand: branding.Name, HomeURL: services.From(ctx).HomeURL(ctx, user)}, err
}

// NotifyPasswordChanged, like the other notices, doesn't fail the change it tells about: a notice that can't go out
// is reported, and nothing goes out through the log mailer.
func NotifyPasswordChanged(ctx context.Context, user models.User) {
	sendNotice(ctx, user, func(branded Branded) mail.Mailable { return PasswordChanged{branded} })
}

func NotifyTwoFactorEnabled(ctx context.Context, user models.User) {
	sendNotice(ctx, user, func(branded Branded) mail.Mailable { return TwoFactorEnabled{branded} })
}

func NotifyTwoFactorDisabled(ctx context.Context, user models.User) {
	sendNotice(ctx, user, func(branded Branded) mail.Mailable { return TwoFactorDisabled{branded} })
}

// NotifyEmailChanged tells both the previous address and the new one.
func NotifyEmailChanged(ctx context.Context, user models.User, previousEmail string) {
	notice := func(branded Branded) mail.Mailable {
		return EmailChanged{Branded: branded, PreviousEmail: previousEmail, NewEmail: user.Email}
	}

	previous := user
	previous.Email = previousEmail
	sendNotice(ctx, previous, notice)
	sendNotice(ctx, user, notice)
}

// MailerConfigured reports whether mail actually goes out: the log mailer only writes to the log.
func MailerConfigured(ctx context.Context) bool {
	return config.From(ctx).Mail.Mailer != "log"
}

func sendNotice(ctx context.Context, user models.User, notice func(Branded) mail.Mailable) {
	if !MailerConfigured(ctx) {
		return
	}

	branded, err := BrandedFor(ctx, user)
	if err == nil {
		err = mail.To(user.MailAddress()).Queue(ctx, notice(branded))
	}

	if err != nil {
		laravel.Report(ctx, err)
	}
}
