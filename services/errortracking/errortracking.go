// Package errortracking sends the errors that the application reports to Sentry.
package errortracking

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/getsentry/sentry-go"
	"go.laravel.com/web"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/time/rate"

	"app/config"
)

const (
	flushTimeout = 2 * time.Second

	// repeatingErrorInterval is for work that runs every few moments, and would report an outage each time.
	repeatingErrorInterval = time.Minute
)

// Tracker does nothing when it has no Sentry project to report to.
type Tracker struct {
	client *sentry.Client
	ticks  sync.Map
}

// New gives a tracker for a DSN that IsValidDSN takes. Without a transport, events are sent in the background.
func New(dsn, environment string, transport sentry.Transport) *Tracker {
	if dsn == "" {
		return &Tracker{}
	}

	client, err := sentry.NewClient(sentry.ClientOptions{
		Dsn:                  dsn,
		Environment:          environment,
		Release:              "koel@" + strings.TrimPrefix(config.Version, "v"),
		Transport:            transport,
		DisableClientReports: true,
		Integrations: func(integrations []sentry.Integration) []sentry.Integration {
			return slices.DeleteFunc(integrations, func(integration sentry.Integration) bool {
				return integration.Name() != "Environment"
			})
		},
	})
	if err != nil {
		return &Tracker{}
	}

	return &Tracker{client: client}
}

func IsValidDSN(dsn string) bool {
	_, err := sentry.NewDsn(dsn)

	return err == nil
}

// Report queues the error and returns at once.
func (tracker *Tracker) Report(ctx context.Context, err error) {
	if tracker.client == nil || wasCanceled(ctx, err) {
		return
	}

	work := workOf(ctx)
	if tick, isTick := work["tick"]; isTick && !tracker.isDue(tick) {
		return
	}

	tracker.client.CaptureEvent(tracker.eventOf(ctx, err, work), nil, nil)
}

// Flush gives the events that wait a moment to be sent, before the process ends.
func (tracker *Tracker) Flush() {
	if tracker.client != nil {
		tracker.client.Flush(flushTimeout)
	}
}

// wasCanceled is for work that stopped because its visitor left, or because Koel is stopping.
func wasCanceled(ctx context.Context, err error) bool {
	return errors.Is(ctx.Err(), context.Canceled) && errors.Is(err, context.Canceled)
}

func (tracker *Tracker) isDue(tick string) bool {
	limit, _ := tracker.ticks.LoadOrStore(tick, &rate.Sometimes{Interval: repeatingErrorInterval})

	isDue := false
	limit.(*rate.Sometimes).Do(func() { isDue = true })

	return isDue
}

func (tracker *Tracker) eventOf(ctx context.Context, err error, work map[string]string) *sentry.Event {
	event := tracker.client.EventFromException(err, sentry.LevelError)
	event.Tags = work
	event.Transaction = transactionOf(ctx, work)
	setStack(event, err)

	for i := range event.Exception {
		event.Exception[i].Value = withoutSecrets(event.Exception[i].Value)
	}

	return event
}

// transactionOf names the work without its address, which can hold a token.
func transactionOf(ctx context.Context, work map[string]string) string {
	if request, isRequest := ctx.(*web.Request); isRequest {
		return strings.TrimSpace(request.Method + " " + request.Route().URI)
	}

	for _, kind := range []string{"job", "task", "tick", "command"} {
		if name, ok := work[kind]; ok {
			return name
		}
	}

	return ""
}

// workOf is what the framework adds to a log line about the request, job, task, tick or command that ctx belongs to.
func workOf(ctx context.Context) map[string]string {
	attributes := attributeCollector{}
	_ = web.LogHandler(attributes).Handle(withoutRecording(ctx), slog.NewRecord(time.Now(), slog.LevelError, "error reported", 0))

	return attributes
}

// withoutRecording keeps the trace's ID, but not the log line that the framework would add to the trace.
func withoutRecording(ctx context.Context) context.Context {
	return trace.ContextWithSpanContext(ctx, trace.SpanContextFromContext(ctx))
}

type attributeCollector map[string]string

func (attributeCollector) Enabled(context.Context, slog.Level) bool { return true }

func (collector attributeCollector) Handle(_ context.Context, record slog.Record) error {
	record.Attrs(func(attribute slog.Attr) bool {
		collector[attribute.Key] = attribute.Value.String()

		return true
	})

	return nil
}

func (collector attributeCollector) WithAttrs([]slog.Attr) slog.Handler { return collector }
func (collector attributeCollector) WithGroup(string) slog.Handler      { return collector }
