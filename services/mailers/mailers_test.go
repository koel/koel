package mailers

import (
	"bufio"
	"net"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"

	gomail "github.com/wneessen/go-mail"
	laravel "go.laravel.com"
	frameworkconfig "go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/processtest"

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

func newClient(t *testing.T) *laraveltest.Client {
	return laraveltest.New(t, laravel.Options{Env: frameworkconfig.NewEnv(nil)})
}

func TestSendmailGetsTheEnvelopeAndTheFrameworksMessageWithoutATimeLimit(t *testing.T) {
	client := newClient(t)
	processes := processtest.New(client)

	email := emailToEveryone()
	if err := NewSendmail(config.SendmailSettings{Program: "/usr/sbin/sendmail"}).Send(client.Context(), email); err != nil {
		t.Fatal(err)
	}

	processes.AssertRanTimes("/usr/sbin/sendmail -oi -f koel@example.com -- "+strings.Join(everyone, " "), 1)

	command := processes.Ran()[0]
	if command.Timeout != 0 {
		t.Errorf("the timeout is %s", command.Timeout)
	}

	assertFrameworksMessage(t, email, command.Input)
}

func TestAFailingSendmailIsAnErrorThatNamesNoRecipient(t *testing.T) {
	for name, answer := range map[string]processtest.Answer{
		"a failed process":  processtest.Result{ExitCode: 1},
		"a missing program": processtest.FailedToStart(exec.ErrNotFound),
	} {
		t.Run(name, func(t *testing.T) {
			client := newClient(t)
			processtest.New(client).Respond("/usr/sbin/sendmail *", answer)

			err := NewSendmail(config.SendmailSettings{Program: "/usr/sbin/sendmail"}).Send(client.Context(), emailToEveryone())
			if err == nil {
				t.Fatal("the send succeeded")
			}

			for _, recipient := range everyone {
				if strings.Contains(err.Error(), recipient) {
					t.Errorf("the error names %s: %v", recipient, err)
				}
			}
		})
	}
}
