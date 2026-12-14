package remotedisk

import (
	"context"
	"errors"
	"io"
	"time"
)

const (
	requestTimeout = time.Minute
	copyTimeout    = 10 * time.Minute

	// stallLimit leaves a slow connection the time for one part of a multipart upload.
	stallLimit = 5 * time.Minute
)

var errStalled = errors.New("the connection stalled")

// whileMoving ends a transfer that moves no data for the limit, as none of the clients does.
func whileMoving(ctx context.Context, limit time.Duration, transfer func(ctx context.Context, moved func()) error) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	timer := time.AfterFunc(limit, func() { cancel(errStalled) })
	defer timer.Stop()

	err := transfer(ctx, func() { timer.Reset(limit) })
	if err != nil && errors.Is(context.Cause(ctx), errStalled) {
		return errStalled
	}

	return err
}

// movingReader says when data moves through it.
type movingReader struct {
	io.Reader
	moved func()
}

func (reader movingReader) Read(data []byte) (int, error) {
	count, err := reader.Reader.Read(data)
	if count > 0 {
		reader.moved()
	}

	return count, err
}

type movingWriter struct {
	io.Writer
	moved func()
}

func (writer movingWriter) Write(data []byte) (int, error) {
	writer.moved()

	return writer.Writer.Write(data)
}
