package config

import (
	"strings"

	"go.laravel.com/config"
)

const (
	SMTP     = "smtp"
	Sendmail = "sendmail"
)

type SMTPEncryption int

const (
	OpportunisticTLS SMTPEncryption = iota
	ImplicitTLS
)

// Mail holds the SMTP and sendmail settings, which the framework has no mailers for.
type Mail struct {
	SMTP     SMTPSettings
	Sendmail SendmailSettings
}

type SMTPSettings struct {
	Host        string
	Port        int
	Encryption  SMTPEncryption
	Username    string
	Password    string
	LocalDomain string
}

type SendmailSettings struct {
	Program string
}

func configureMail(mail *config.Mail, env *config.Env) {
	mail.Failover = []string{SMTP, "log"}

	switch mailer := env.String("MAIL_MAILER", SMTP); mailer {
	case "array":
		mail.Mailer = "log"
	default:
		mail.Mailer = mailer
	}
}

func MailFromEnv(env *config.Env) Mail {
	return Mail{SMTP: smtpSettings(env), Sendmail: sendmailSettings(env)}
}

func smtpSettings(env *config.Env) SMTPSettings {
	port := env.Int("MAIL_PORT", 587)
	encryption := OpportunisticTLS
	switch env.String("MAIL_ENCRYPTION", "") {
	case "ssl", "smtps":
		encryption = ImplicitTLS
	default:
		if port == 465 {
			encryption = ImplicitTLS
		}
	}

	return SMTPSettings{
		Host:        env.String("MAIL_HOST", "smtp.mailgun.org"),
		Port:        port,
		Encryption:  encryption,
		Username:    env.String("MAIL_USERNAME", ""),
		Password:    env.String("MAIL_PASSWORD", ""),
		LocalDomain: env.String("MAIL_EHLO_DOMAIN", ""),
	}
}

func sendmailSettings(env *config.Env) SendmailSettings {
	program, _, _ := strings.Cut(strings.TrimSpace(env.String("MAIL_SENDMAIL_PATH", "")), " ")
	if program == "" {
		program = "/usr/sbin/sendmail"
	}

	return SendmailSettings{Program: program}
}
