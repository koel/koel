// Package subsonicapi reads the parameters of the Subsonic API, whose paths start with /rest, and writes its answers.
package subsonicapi

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"regexp"

	"go.laravel.com/web"

	"app/config"
	"app/services/subsonic"
)

const (
	apiVersion = "1.16.1"

	// PathPrefix starts the path of every endpoint.
	PathPrefix = "/rest/"
)

var javaScriptPath = regexp.MustCompile(`^[$_\p{L}][$_\p{L}\p{Mn}\p{Mc}\p{Nd}\p{Pc}]*(\.[$_\p{L}][$_\p{L}\p{Mn}\p{Mc}\p{Nd}\p{Pc}]*)*$`)

type envelope struct {
	Status        string     `json:"status"`
	Version       string     `json:"version"`
	Type          string     `json:"type"`
	ServerVersion string     `json:"serverVersion"`
	OpenSubsonic  bool       `json:"openSubsonic"`
	Error         *failure   `json:"error,omitzero"`
	Payload       namedValue `json:",embed"`
}

type failure struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type namedValue map[string]any

// OK answers without a payload.
func OK(r *web.Request) *web.Response {
	return render(r, newEnvelope("ok"))
}

// Answer puts the value under the name the endpoint gives it.
func Answer(r *web.Request, name string, value any) *web.Response {
	answer := newEnvelope("ok")
	answer.Payload = namedValue{name: value}

	return render(r, answer)
}

func failureOf(err *subsonic.Error) envelope {
	answer := newEnvelope("failed")
	answer.Error = &failure{Code: err.Code, Message: err.Message}

	return answer
}

func newEnvelope(status string) envelope {
	return envelope{
		Status:        status,
		Version:       apiVersion,
		Type:          "koel",
		ServerVersion: config.Version,
		OpenSubsonic:  true,
	}
}

func render(r *web.Request, answer envelope) *web.Response {
	parameters := parametersOf(r)
	last := func(name string) string {
		values := parameters[name]
		if len(values) == 0 {
			return ""
		}

		return values[len(values)-1]
	}

	switch last("f") {
	case "json":
		return renderJSON(answer)
	case "jsonp":
		return renderJSONP(last("callback"), answer)
	default:
		return renderXML(answer)
	}
}

func renderJSON(answer envelope) *web.Response {
	body, err := json.Marshal(map[string]envelope{rootElement: answer}, jsontext.AllowInvalidUTF8(true))
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(string(body)).WithHeader("Content-Type", "application/json")
}

func renderJSONP(callback string, answer envelope) *web.Response {
	if !javaScriptPath.MatchString(callback) {
		return renderJSON(failureOf(subsonic.ErrMissingParameter))
	}

	body, err := json.Marshal(map[string]envelope{rootElement: answer},
		jsontext.AllowInvalidUTF8(true), jsontext.EscapeForHTML(true), jsontext.EscapeForJS(true))
	if err != nil {
		return web.Fail(err)
	}

	return web.Text("/**/"+callback+"("+string(body)+");").WithHeader("Content-Type", "text/javascript")
}
