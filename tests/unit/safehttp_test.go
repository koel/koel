package unit_test

import (
	"net/http"
	"testing"

	"go.laravel.com/httpclienttest"

	"app/services/safehttp"
	"app/tests"
)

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
