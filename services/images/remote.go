package images

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.laravel.com/httpclient"

	"app/services"
	"app/services/safehttp"
	"app/services/version"
)

const (
	maxRemoteSize = 20 << 20
	remoteTimeout = 30 * time.Second
)

// StoreFromURL stores an image an online source links to. The address may lead anywhere but to the server's own
// network.
func StoreFromURL(ctx context.Context, address string, config WritingConfig) (string, error) {
	source, err := fetch(ctx, address)
	if err != nil {
		return "", fmt.Errorf("failed to fetch image from URL: %w", err)
	}

	return StoreBytes(ctx, source, config, "")
}

// fetch tries twice, since some hosts serve images only to browsers, while others, like Wikimedia, refuse clients
// posing as one.
func fetch(ctx context.Context, address string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, remoteTimeout)
	defer cancel()

	client := services.From(ctx).SafeHTTP.EnsureSuccessful()
	response, err := client.UserAgent(safehttp.BrowserUserAgent).Stream(ctx, http.MethodGet, address)
	if refusal, ok := errors.AsType[*httpclient.StatusError](err); ok && refusal.Response.ClientError() {
		response, err = client.UserAgent(version.UserAgent(ctx)).Stream(ctx, http.MethodGet, address)
	}
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	source, err := io.ReadAll(io.LimitReader(response.Body, maxRemoteSize+1))
	if err != nil {
		return nil, err
	}

	if len(source) > maxRemoteSize {
		return nil, ErrImageTooLarge
	}

	return source, nil
}
