// Package remoteurls checks the URLs that users give Koel to read from.
package remoteurls

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/services"
	"app/services/safehttp"
)

const timeout = 10 * time.Second

// Public accepts a URL that answers, and that isn't on the server's own network.
var Public = rule.Func(func(ctx context.Context, field validation.Field) error {
	_, err := headersOf(ctx, field.String(), func(*httpclient.Response) bool { return true })

	return failUnreachable(field, err)
})

// AudioStream accepts a URL that answers with audio.
var AudioStream = rule.Func(func(ctx context.Context, field validation.Field) error {
	headers, err := headersOf(ctx, field.String(), (*httpclient.Response).Successful)
	if err != nil {
		return failUnreachable(field, err)
	}

	if !strings.HasPrefix(headers.Get("Content-Type"), "audio/") {
		return field.Fail("The :attribute doesn't look like a valid radio station URL.")
	}

	return nil
})

// headersOf asks with HEAD, then with GET, without the body, when the answer isn't enough, as many stations only know
// GET.
func headersOf(ctx context.Context, address string, isEnough func(response *httpclient.Response) bool) (http.Header, error) {
	client := services.From(ctx).SafeHTTP.Timeout(timeout)

	answer, err := client.Head(ctx, address)
	if err == nil && isEnough(answer) {
		return answer.Header, nil
	}
	if safehttp.IsUnsafeURLError(err) {
		return nil, err
	}

	response, err := client.Header("Icy-MetaData", "1").Stream(ctx, http.MethodGet, address)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	return response.Header, nil
}

func failUnreachable(field validation.Field, err error) error {
	switch {
	case err == nil:
		return nil
	case safehttp.IsUnsafeURLError(err):
		return field.Fail("The :attribute must point to a public URL.")
	default:
		return field.Fail("The :attribute couldn't be reached.")
	}
}
