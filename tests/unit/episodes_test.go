package unit_test

import (
	"errors"
	"io"
	"net/http"
	"testing"

	"app/models"
	"app/services"
	"app/services/podcasts"
	"app/tests"
)

type roundTripper func(request *http.Request) *http.Response

func (trip roundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return trip(request), nil
}

type countingBody struct{ reads int }

func (body *countingBody) Read([]byte) (int, error) {
	body.reads++

	return 0, errors.New("the episode is read")
}

func (*countingBody) Close() error { return nil }

func TestFindingWhereAnEpisodePlaysDoesNotReadIt(t *testing.T) {
	client := tests.New(t)
	body := &countingBody{}
	app := services.From(client.Context())
	app.SafeHTTP = app.SafeHTTP.Transport(roundTripper(func(request *http.Request) *http.Response {
		if request.URL.Host == "track.example.com" {
			return &http.Response{
				StatusCode: http.StatusFound,
				Header:     http.Header{"Location": {"https://cdn.example.com/one.mp3"}},
				Body:       http.NoBody,
				Request:    request,
			}
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Access-Control-Allow-Origin": {"*"}},
			Body:       io.ReadCloser(body),
			Request:    request,
		}
	}))

	url := podcasts.FindStreamableURL(client.Context(), models.Song{Path: "https://track.example.com/one.mp3"})

	if url != "https://cdn.example.com/one.mp3" || body.reads != 0 {
		t.Fatalf("found %q after reading %d times", url, body.reads)
	}
}
