package radio

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// UntilShutdown ends a stream that has no end of its own as soon as the server is told to stop, which otherwise waits
// for it as long as SERVER_SHUTDOWN_TIMEOUT allows.
func UntilShutdown(ctx context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
}
