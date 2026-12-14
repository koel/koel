// Package mailers sends mail through the SMTP server or the sendmail program Koel's settings name.
package mailers

import (
	"context"
	"errors"
	"fmt"
	"slices"

	gomail "github.com/wneessen/go-mail"
	"github.com/wneessen/go-mail/smtp"
	"go.laravel.com/mail"
	"go.laravel.com/process"

	"app/config"
)

type SMTP struct {
	settings config.SMTPSettings
	dial     gomail.DialContextFunc
}

func NewSMTP(settings config.SMTPSettings) SMTP {
	return SMTP{settings: settings}
}

func (transport SMTP) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	client, err := gomail.NewClient(transport.settings.Host, transport.clientOptions()...)
	if err != nil {
		return err
	}

	connection, err := client.DialToSMTPClientWithContext(ctx)
	if err != nil {
		return err
	}

	if err := deliver(connection, email.From.Email, recipientsOf(email), message); err != nil {
		_ = client.CloseWithSMTPClient(connection)

		return err
	}

	return client.CloseWithSMTPClient(connection)
}

func deliver(connection *smtp.Client, sender string, recipients []string, message []byte) error {
	if err := connection.Mail(sender); err != nil {
		return err
	}

	for _, recipient := range recipients {
		if err := connection.Rcpt(recipient); err != nil {
			return err
		}
	}

	writer, err := connection.Data()
	if err != nil {
		return err
	}

	if _, err := writer.Write(message); err != nil {
		return err
	}

	return writer.Close()
}

func (transport SMTP) clientOptions() []gomail.Option {
	settings := transport.settings
	options := []gomail.Option{gomail.WithPort(settings.Port)}

	if settings.Encryption == config.ImplicitTLS {
		options = append(options, gomail.WithSSL())
	} else {
		options = append(options, gomail.WithTLSPolicy(gomail.TLSOpportunistic))
	}

	if transport.dial != nil {
		options = append(options, gomail.WithDialContextFunc(transport.dial))
	}

	if settings.LocalDomain != "" {
		options = append(options, gomail.WithHELO(settings.LocalDomain))
	}

	if settings.Username != "" {
		options = append(options,
			gomail.WithSMTPAuth(gomail.SMTPAuthAutoDiscover),
			gomail.WithUsername(settings.Username),
			gomail.WithPassword(settings.Password),
		)
	}

	return options
}

type Sendmail struct {
	settings config.SendmailSettings
}

func NewSendmail(settings config.SendmailSettings) Sendmail {
	return Sendmail{settings: settings}
}

func (transport Sendmail) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	arguments := append([]string{"-oi", "-f", email.From.Email, "--"}, recipientsOf(email)...)
	result, err := process.Input(string(message)).
		Timeout(0).
		Run(ctx, transport.settings.Program, arguments...)
	if err != nil {
		errorWithoutRecipients := errors.Unwrap(err)

		return fmt.Errorf("mailers: sendmail failed: %w", errorWithoutRecipients)
	}

	if result.Failed() {
		return fmt.Errorf("mailers: sendmail failed with exit code %d: %s%s", result.ExitCode, result.Output, result.ErrorOutput)
	}

	return nil
}

func recipientsOf(email *mail.Email) []string {
	var recipients []string
	for _, address := range slices.Concat(email.To, email.CC, email.BCC) {
		recipients = append(recipients, address.Email)
	}

	return recipients
}
