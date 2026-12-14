package feature_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/services"
	"app/services/errortracking"
	"app/tests"
)

var errBroken = errors.New("something broke")

type sentEvents struct {
	events []*sentry.Event
}

func (*sentEvents) Configure(sentry.ClientOptions)        {}
func (*sentEvents) Flush(time.Duration) bool              { return true }
func (*sentEvents) FlushWithContext(context.Context) bool { return true }
func (*sentEvents) Close()                                {}
func (sent *sentEvents) SendEvent(event *sentry.Event)    { sent.events = append(sent.events, event) }

type brokenParts struct{}

func (brokenParts) Install(_ testing.TB, options *laravel.Options) {
	api := options.Routes.API
	options.Routes.API = func(route *routing.Router, cfg *config.Config) {
		api(route, cfg)
		route.Post("/returned/{token}", func(*web.Request) *web.Response { return web.Fail(errBroken) })
		route.Get("/reported", reportBrokenPart)
	}
	options.Commands = append(options.Commands, &brokenCommand{})
	options.Ticks = append(options.Ticks, laravel.Tick{Name: "broken", Every: time.Hour, Run: func(ctx context.Context) error {
		laravel.Report(ctx, errBroken)

		return nil
	}})
}

func reportBrokenPart(r *web.Request) *web.Response {
	laravel.Report(r, errBroken)

	return web.NoContent()
}

type brokenCommand struct{}

func (*brokenCommand) Name() string                                { return "broken" }
func (*brokenCommand) Description() string                         { return "Fail" }
func (*brokenCommand) Run(context.Context, *console.Console) error { return errBroken }

func newTrackedClient(t *testing.T) (*laraveltest.Client, *sentEvents) {
	t.Helper()

	client, sent := tests.New(t, brokenParts{}), &sentEvents{}
	services.From(client.Context()).Errors = errortracking.New("https://key@sentry.example.com/1", "testing", sent)

	return client, sent
}

func TestAFailedRequestIsSentToSentryWithoutItsData(t *testing.T) {
	client, sent := newTrackedClient(t)

	client.WithToken("bearer-secret").WithHeader("X-Api-Key", "header-secret").WithCookie("koel", "cookie-secret").
		PostJSON("/api/returned/path-secret?t=query-secret", map[string]string{"password": "body-secret"}).
		AssertStatus(http.StatusInternalServerError)

	if len(sent.events) != 1 {
		t.Fatalf("%d events were sent, want 1", len(sent.events))
	}

	event := sent.events[0]
	if event.Transaction != "POST /api/returned/{token}" || event.Tags["request_id"] == "" {
		t.Errorf("the event is of %q with the tags %v", event.Transaction, event.Tags)
	}
	if last := event.Exception[len(event.Exception)-1]; last.Value != errBroken.Error() || last.Stacktrace != nil {
		t.Errorf("the error is %+v", last)
	}

	contents, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(contents, []byte("-secret")) {
		t.Errorf("the event holds a secret: %s", contents)
	}
}

func TestAReportedErrorShowsWhereItWasReported(t *testing.T) {
	client, sent := newTrackedClient(t)

	client.Get("/api/reported").AssertNoContent()

	frames := sent.events[0].Exception[0].Stacktrace.Frames
	if last := frames[len(frames)-1]; last.Function != "reportBrokenPart" || !last.InApp {
		t.Errorf("the stack ends in %+v", last)
	}
}

func TestAFailedCommandIsSentToSentry(t *testing.T) {
	client, sent := newTrackedClient(t)

	client.Command("broken").AssertFailed()

	if len(sent.events) != 1 || sent.events[0].Transaction != "broken" {
		t.Errorf("the events %+v were sent, want one of the command", sent.events)
	}
}

func TestATickThatKeepsFailingIsSentToSentryOnce(t *testing.T) {
	client, sent := newTrackedClient(t)

	for range 3 {
		if err := client.Tick("broken"); err != nil {
			t.Fatal(err)
		}
	}

	if len(sent.events) != 1 {
		t.Errorf("%d events were sent, want 1", len(sent.events))
	}
}

func TestWorkThatWasCanceledIsNotSentToSentry(t *testing.T) {
	client, sent := newTrackedClient(t)
	ctx, cancel := context.WithCancel(client.Context())
	cancel()

	laravel.Report(ctx, ctx.Err())

	if len(sent.events) != 0 {
		t.Errorf("%d events were sent, want none", len(sent.events))
	}
}

type logTo struct{ output *bytes.Buffer }

func (logs logTo) Install(_ testing.TB, options *laravel.Options) {
	options.Logger = slog.New(slog.NewTextHandler(logs.output, nil))
}

func TestAnInvalidSentryDSNIsLoggedWithoutStoppingKoel(t *testing.T) {
	var output bytes.Buffer
	client := tests.New(t, brokenParts{}, logTo{&output}, laraveltest.Env(map[string]string{"SENTRY_LARAVEL_DSN": "https://sentry.example.com/dsn-secret"}))

	client.Get("/api/reported").AssertNoContent()

	if logs := output.String(); !strings.Contains(logs, "SENTRY_LARAVEL_DSN") || strings.Contains(logs, "dsn-secret") {
		t.Errorf("the log is %s", logs)
	}
}
