package errortracking

import (
	"testing"

	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

type recordingSpan struct {
	noop.Span
	events []string
}

func (*recordingSpan) IsRecording() bool { return true }

func (span *recordingSpan) AddEvent(name string, _ ...trace.EventOption) {
	span.events = append(span.events, name)
}

func TestReadingTheWorkAddsNothingToItsTrace(t *testing.T) {
	span := &recordingSpan{}

	workOf(trace.ContextWithSpan(t.Context(), span))

	if len(span.events) != 0 {
		t.Errorf("the trace got the events %v", span.events)
	}
}
