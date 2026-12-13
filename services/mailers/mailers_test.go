package mailers

import (
	"bufio"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	gomail "github.com/wneessen/go-mail"
	"go.laravel.com/mail"

	"app/config"
)

func clientFor(t *testing.T, settings config.SMTPSettings) *gomail.Client {
	t.Helper()

	client, err := gomail.NewClient(settings.Host, NewSMTP(settings).clientOptions()...)
	if err != nil {
		t.Fatal(err)
	}

	return client
}

func TestSMTPConnectsToTheConfiguredServerWithOpportunisticTLS(t *testing.T) {
	client := clientFor(t, config.SMTPSettings{Host: "mailhog", Port: 1025, Encryption: config.OpportunisticTLS})

	if client.ServerAddr() != "mailhog:1025" {
		t.Errorf("the server is %s", client.ServerAddr())
	}

	if client.TLSPolicy() != gomail.TLSOpportunistic.String() {
		t.Errorf("the TLS policy is %s", client.TLSPolicy())
	}
}

func emailToEveryone() *mail.Email {
	return &mail.Email{
		ID:          "message",
		From:        mail.Address{Email: "koel@example.com"},
		To:          []mail.Address{{Email: "to@example.com"}},
		CC:          []mail.Address{{Email: "cc@example.com"}},
		BCC:         []mail.Address{{Email: "bcc@example.com"}},
		Subject:     "Hello",
		Text:        "Hi",
		HTML:        "<p>Hi</p>",
		Attachments: []mail.Attachment{mail.AttachData([]byte("cover"), "cover.txt")},
	}
}

var randomMIMEParts = regexp.MustCompile(`(?m)^Date: .*$|[0-9a-f]{60}`)

func assertFrameworksMessage(t *testing.T, email *mail.Email, message string) {
	t.Helper()

	mime, err := email.MIME(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if randomMIMEParts.ReplaceAllString(message, "") != randomMIMEParts.ReplaceAllString(string(mime), "") {
		t.Errorf("the message is %q", message)
	}
}

var everyone = []string{"to@example.com", "cc@example.com", "bcc@example.com"}

type smtpSession struct {
	sender     string
	recipients []string
	message    string
}

func serveOneSMTPSession(listener net.Listener, sessions chan<- smtpSession) {
	connection, err := listener.Accept()
	if err != nil {
		close(sessions)

		return
	}
	defer connection.Close()

	var session smtpSession
	reader := bufio.NewReader(connection)
	reply := func(line string) { connection.Write([]byte(line + "\r\n")) }

	reply("220 localhost ESMTP")
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			sessions <- session

			return
		}

		line = strings.TrimRight(line, "\r\n")
		switch command := strings.ToUpper(line); {
		case strings.HasPrefix(command, "EHLO"):
			reply("250 localhost")
		case strings.HasPrefix(command, "MAIL FROM:"):
			session.sender = strings.Trim(line[len("MAIL FROM:"):], "<> ")
			reply("250 OK")
		case strings.HasPrefix(command, "RCPT TO:"):
			session.recipients = append(session.recipients, strings.Trim(line[len("RCPT TO:"):], "<> "))
			reply("250 OK")
		case command == "DATA":
			reply("354 Go ahead")
			for {
				data, err := reader.ReadString('\n')
				if err != nil || data == ".\r\n" {
					break
				}
				session.message += data
			}
			reply("250 Queued")
		case command == "QUIT":
			reply("221 Bye")
			sessions <- session

			return
		default:
			reply("250 OK")
		}
	}
}

func TestSMTPSendsTheFrameworksMessageToEveryRecipient(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	sessions := make(chan smtpSession, 1)
	go serveOneSMTPSession(listener, sessions)

	email := emailToEveryone()
	settings := config.SMTPSettings{Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port, Encryption: config.OpportunisticTLS}
	if err := NewSMTP(settings).Send(t.Context(), email); err != nil {
		t.Fatal(err)
	}

	session := <-sessions
	if session.sender != "koel@example.com" || !slices.Equal(session.recipients, everyone) {
		t.Errorf("the envelope is %s to %v", session.sender, session.recipients)
	}

	assertFrameworksMessage(t, email, session.message)
}

func TestSendmailGetsTheEnvelopeAndTheFrameworksMessage(t *testing.T) {
	directory := t.TempDir()
	output := filepath.Join(directory, "output")
	program := filepath.Join(directory, "sendmail")
	script := "#!/bin/sh\necho \"$@\" > " + output + "\ncat >> " + output + "\n"
	if err := os.WriteFile(program, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	email := emailToEveryone()
	if err := NewSendmail(config.SendmailSettings{Program: program}).Send(t.Context(), email); err != nil {
		t.Fatal(err)
	}

	written, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}

	arguments, message, _ := strings.Cut(string(written), "\n")
	if want := "-oi -f koel@example.com -- " + strings.Join(everyone, " "); arguments != want {
		t.Errorf("the arguments are %q", arguments)
	}

	assertFrameworksMessage(t, email, message)
}

func TestAFailingSendmailIsAnError(t *testing.T) {
	if err := NewSendmail(config.SendmailSettings{Program: "/usr/bin/false"}).Send(t.Context(), emailToEveryone()); err == nil {
		t.Error("the send succeeded")
	}
}
