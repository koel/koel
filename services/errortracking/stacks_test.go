package errortracking

import (
	"errors"
	"fmt"
	"testing"

	"github.com/getsentry/sentry-go"
	"go.laravel.com/queue"
	"go.laravel.com/schedule"
	"go.laravel.com/web"
)

const panicStack = `goroutine 7 [running]:
app/services/podcasts.(*Feed).refresh(0xc000123456, {0x1, 0x2})
	/srv/koel/services/podcasts/podcasts.go:42 +0x1d
go.laravel.com/web.(*Kernel).ServeHTTP(...)
	/go/pkg/mod/go.laravel.com@v0.3.0/web/kernel.go:100
created by net/http.(*Server).Serve in goroutine 1
	/go/src/net/http/server.go:3000 +0x2e
`

func TestAPanicShowsWhereItHappened(t *testing.T) {
	for _, panicked := range []error{
		&web.PanicError{Value: "broken", Stack: []byte(panicStack)},
		&queue.PanicError{Value: "broken", Stack: []byte(panicStack)},
		&schedule.PanicError{Value: "broken", Stack: []byte(panicStack)},
	} {
		event := sentry.NewEvent()
		err := fmt.Errorf("refreshing: %w", errors.Join(panicked))
		event.SetException(err, 10)

		setStack(event, err)

		var traces []*sentry.Stacktrace
		for _, exception := range event.Exception {
			if exception.Stacktrace != nil {
				traces = append(traces, exception.Stacktrace)
			}
		}

		if len(traces) != 1 || len(traces[0].Frames) != 2 {
			t.Fatalf("%T has the stacks %+v, want one with two frames", panicked, traces)
		}

		last := traces[0].Frames[1]
		if last.Module != "app/services/podcasts" || last.Function != "(*Feed).refresh" || last.Lineno != 42 || !last.InApp {
			t.Errorf("%T happened in %+v", panicked, last)
		}
	}
}
