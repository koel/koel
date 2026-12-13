// Package mails holds the emails Koel sends.
package mails

import (
	"context"
	"encoding/json/v2"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/mail"

	"app/models"
	"app/repositories"
	"app/services"
)

// ResetLinkLifetime is how long the framework's password broker keeps a reset link working.
const ResetLinkLifetime = time.Hour

// Branded is what every email shows: whom it greets, and the name of the brand it comes from.
type Branded struct {
	UserName string
	Brand    string
}

type ResetPassword struct {
	Branded
	URL     string
	Minutes int
}

func (m ResetPassword) Build() mail.Message {
	return mail.Message{Subject: "Reset your " + m.Brand + " password", View: "mails.reset-password", Data: m}
}

type PasswordChanged struct{ Branded }

func (m PasswordChanged) Build() mail.Message {
	return mail.Message{Subject: "Your password was changed", View: "mails.password-changed", Data: m}
}

type TwoFactorEnabled struct{ Branded }

func (m TwoFactorEnabled) Build() mail.Message {
	return mail.Message{Subject: "Two-factor authentication was turned on", View: "mails.two-factor-enabled", Data: m}
}

type TwoFactorDisabled struct{ Branded }

func (m TwoFactorDisabled) Build() mail.Message {
	return mail.Message{Subject: "Two-factor authentication was turned off", View: "mails.two-factor-disabled", Data: m}
}

// BrandedFor greets the user under the name of their organization's brand on Koel Plus, and the app's name
// otherwise.
func BrandedFor(ctx context.Context, user models.User) (Branded, error) {
	brand, err := brandName(ctx, user.OrganizationID)

	return Branded{UserName: user.Name, Brand: brand}, err
}

func brandName(ctx context.Context, organizationID string) (string, error) {
	appName := config.From(ctx).App.Name

	plus, err := services.IsPlus(ctx)
	if !plus || err != nil {
		return appName, err
	}

	setting, err := repositories.FindOrganizationSetting(ctx, "branding", organizationID)
	if setting == nil || err != nil {
		return appName, err
	}

	var branding struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(setting.Value.V, &branding) != nil || branding.Name == "" {
		return appName, nil
	}

	return branding.Name, nil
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
