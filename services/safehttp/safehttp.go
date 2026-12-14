// Package safehttp sends requests to addresses that come from outside, such as podcast feeds and radio stations,
// without reaching hosts on the server's own network. Every connection is checked after its host is resolved, also
// when it follows a redirect, so a second DNS answer can't change where it goes.
package safehttp

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"time"

	"code.dny.dev/ssrf"
	"go.laravel.com/httpclient"
)

// BrowserUserAgent is for the hosts that serve only browsers.
const BrowserUserAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36"

const (
	connectTimeout = 10 * time.Second
	maxRedirects   = 5
)

var guardian = ssrf.New(ssrf.WithAnyPort())

type UnsafeURLError struct {
	URL string
}

func (err *UnsafeURLError) Error() string {
	return "Refusing to fetch URL that does not resolve to a public host: " + err.URL
}

func NewClient() *httpclient.Client {
	dialer := net.Dialer{Timeout: connectTimeout, KeepAlive: 30 * time.Second, Control: guardian.Safe}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = dialer.DialContext

	return httpclient.Transport(transport).
		CheckRedirect(checkRedirect).
		BeforeSending(func(request *http.Request) error { return check(request.URL) })
}

// IsSafeURL reports whether the URL is one the client would try: HTTP or HTTPS, and not an internal address written
// out. Host names are resolved, and refused, only when a request is sent.
func IsSafeURL(address string) bool {
	parsed, err := url.Parse(address)

	return err == nil && check(parsed) == nil
}

// IsUnsafeURLError reports whether a request failed because its URL, or a redirect, leads to an internal host.
func IsUnsafeURLError(err error) bool {
	_, isUnsafe := errors.AsType[*UnsafeURLError](err)

	return isUnsafe || errors.Is(err, ssrf.ErrProhibitedIP)
}

func checkRedirect(request *http.Request, via []*http.Request) error {
	if len(via) > maxRedirects {
		return http.ErrUseLastResponse
	}

	return check(request.URL)
}

func check(address *url.URL) error {
	if address.Scheme != "http" && address.Scheme != "https" || address.Hostname() == "" {
		return &UnsafeURLError{address.String()}
	}

	if ip, err := netip.ParseAddr(address.Hostname()); err == nil && guardian.SafeAddr(ip) != nil {
		return &UnsafeURLError{address.String()}
	}

	return nil
}
