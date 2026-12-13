package unit_test

import (
	"net/http"
	"testing"

	"go.laravel.com/httpclienttest"

	"app/services/safehttp"
	"app/tests"
)

func TestInternalAddressesAreRefused(t *testing.T) {
	for address, isSafe := range map[string]bool{
		"https://example.com/feed":       true,
		"http://example.com:8000/stream": true,
		"http://93.184.216.34/":          true,
		"http://127.0.0.1/":              false,
		"http://10.0.0.1/admin":          false,
		"http://169.254.169.254/latest":  false,
		"http://100.64.0.1/":             false,
		"http://[::1]/":                  false,
		"http://[::ffff:127.0.0.1]/":     false,
		"http://[fd00::1]/":              false,
		"file:///etc/passwd":             false,
		"ftp://example.com/feed":         false,
		"example.com":                    false,
	} {
		if safehttp.IsSafeURL(address) != isSafe {
			t.Errorf("%s should be safe: %t", address, isSafe)
		}
	}
}

func TestARedirectToAnInternalAddressIsRefused(t *testing.T) {
	client := tests.New(t)
	fake := httpclienttest.New(client).Respond("example.com/*", movedTo("http://10.0.0.1/admin"))

	_, err := safehttp.NewClient().Get(client.Context(), "https://example.com/feed")

	if !safehttp.IsUnsafeURLError(err) {
		t.Fatalf("got %v", err)
	}
	fake.AssertSentCount(1)
}

func TestAHostNameThatLeadsToAnInternalAddressIsRefusedBeforeConnecting(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).AllowStrayRequests("localhost*")

	_, err := safehttp.NewClient().Get(client.Context(), "http://localhost:9/feed")

	if !safehttp.IsUnsafeURLError(err) {
		t.Fatalf("got %v", err)
	}
}

func TestAnEndlessRedirectStopsAfterFive(t *testing.T) {
	client := tests.New(t)
	fake := httpclienttest.New(client).Respond("example.com/*", movedTo("https://example.com/again"))

	response, err := safehttp.NewClient().Get(client.Context(), "https://example.com/feed")

	if err != nil || response.Status != http.StatusFound {
		t.Fatalf("got %v, %v", response, err)
	}
	fake.AssertSentCount(6)
}
