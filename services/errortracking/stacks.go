package errortracking

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"runtime"
	"slices"
	"strings"

	"github.com/getsentry/sentry-go"
	"github.com/maruel/panicparse/v2/stack"
	"go.laravel.com/queue"
	"go.laravel.com/schedule"
	"go.laravel.com/web"
)

const (
	applicationModule = "app/"
	frameworkModule   = "go.laravel.com"
)

// setStack shows where a panic happened, or where our code reported the error. Sentry groups by stack, so an error that
// our code returned goes without one: its stack would be the framework's, the same for every error.
func setStack(event *sentry.Event, err error) {
	if len(event.Exception) == 0 {
		return
	}

	outermost := &event.Exception[len(event.Exception)-1]
	if panicked := panicIn(err); panicked != nil {
		outermost.Stacktrace = nil
		index := slices.IndexFunc(event.Exception, func(exception sentry.Exception) bool {
			return exception.Type == fmt.Sprintf("%T", panicked.err)
		})
		if index >= 0 {
			event.Exception[index].Stacktrace = stackOfPanic(panicked.stack)
		}

		return
	}

	outermost.Stacktrace = stackOfReport(outermost.Stacktrace)
}

type recoveredPanic struct {
	err   error
	stack []byte
}

func panicIn(err error) *recoveredPanic {
	if panicked, ok := errors.AsType[*web.PanicError](err); ok {
		return &recoveredPanic{panicked, panicked.Stack}
	}

	if panicked, ok := errors.AsType[*queue.PanicError](err); ok {
		return &recoveredPanic{panicked, panicked.Stack}
	}

	if panicked, ok := errors.AsType[*schedule.PanicError](err); ok {
		return &recoveredPanic{panicked, panicked.Stack}
	}

	return nil
}

func stackOfPanic(text []byte) *sentry.Stacktrace {
	snapshot, _, err := stack.ScanSnapshot(bytes.NewReader(text), io.Discard, &stack.Opts{})
	if snapshot == nil || len(snapshot.Goroutines) == 0 || err != nil && !errors.Is(err, io.EOF) {
		return nil
	}

	calls := snapshot.Goroutines[0].Stack.Calls
	frames := make([]sentry.Frame, 0, len(calls))
	for _, call := range slices.Backward(calls) {
		frame := sentry.NewFrame(runtime.Frame{File: call.RemoteSrcPath, Line: call.Line})
		frame.Module, frame.Function = call.Func.ImportPath, call.Func.Name
		frames = append(frames, frame)
	}

	return &sentry.Stacktrace{Frames: markOurs(frames)}
}

// stackOfReport ends at the code that called laravel.Report. Frames are in order from the first call to the last.
func stackOfReport(trace *sentry.Stacktrace) *sentry.Stacktrace {
	if trace == nil {
		return nil
	}

	frames := trace.Frames
	for i := range frames {
		frames[i].Module = withoutEscapes(frames[i].Module)
	}

	hook := slices.IndexFunc(frames, func(frame sentry.Frame) bool {
		return strings.HasPrefix(frame.Module, frameworkModule) && strings.EqualFold(lastName(frame.Function), "report")
	})
	if hook < 1 || !strings.HasPrefix(frames[hook-1].Module, applicationModule) {
		return nil
	}

	return &sentry.Stacktrace{Frames: markOurs(frames[:hook])}
}

// withoutEscapes undoes what Go does to a package whose name has a dot, as in go%2elaravel%2ecom.
func withoutEscapes(module string) string {
	if unescaped, err := url.PathUnescape(module); err == nil {
		return unescaped
	}

	return module
}

func lastName(function string) string {
	return function[strings.LastIndex(function, ".")+1:]
}

func markOurs(frames []sentry.Frame) []sentry.Frame {
	for i, frame := range frames {
		frames[i].InApp = frame.Module == "main" || strings.HasPrefix(frame.Module, applicationModule)
	}

	return frames
}
