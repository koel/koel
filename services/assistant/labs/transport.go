package labs

import (
	"io"
	"net/http"
	"time"

	"go.laravel.com/httpclient"
)

// silenceTimeout is how long a lab may send nothing, which a model that thinks before it answers does.
const silenceTimeout = time.Minute

// transport sends a lab's requests through the framework's client, so tests can fake them. The labs' packages add
// headers from the server's environment, which belong to someone else's account.
type transport struct{}

var client = &http.Client{Transport: transport{}, CheckRedirect: stayOnHost}

func (transport) Do(request *http.Request) (*http.Response, error) {
	return transport{}.RoundTrip(request)
}

func (transport) RoundTrip(request *http.Request) (*http.Response, error) {
	var body []byte
	if request.Body != nil {
		defer request.Body.Close()

		var err error
		if body, err = io.ReadAll(request.Body); err != nil {
			return nil, err
		}
	}

	headers := request.Header.Clone()
	headers.Del("Accept-Encoding")
	headers.Del("OpenAI-Organization")
	headers.Del("OpenAI-Project")
	if headers.Get("X-Api-Key") != "" {
		headers.Del("Authorization")
	}

	sender := httpclient.Timeout(silenceTimeout).CheckRedirect(stayOnHost)
	if body != nil {
		sender = sender.Body(body, headers.Get("Content-Type"))
	}
	for name := range headers {
		sender = sender.Header(name, headers.Get(name))
	}

	response, err := sender.Stream(request.Context(), request.Method, request.URL.String())
	if err != nil {
		return nil, err
	}
	response.Request = request

	return response, nil
}

// stayOnHost keeps a redirect from taking the API key to another host.
func stayOnHost(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
