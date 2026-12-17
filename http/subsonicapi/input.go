package subsonicapi

import (
	"io"
	"mime"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strings"

	"go.laravel.com/web"

	"app/services/subsonic"
)

const formType = "application/x-www-form-urlencoded"

// ReadBody reads a form body before the guard, as clients may sign in with it.
var ReadBody = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	if contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); contentType != formType || r.Body == nil {
		return next(r)
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return web.Fail(err)
	}
	r.PostForm = parseLeniently(string(body))

	return next(r)
})

// Input reads the parameters as T. Subsonic has one code for a parameter that is missing, one that is given twice and
// one that isn't valid. A list is a parameter given any number of times.
func Input[T any](r *web.Request) (T, error) {
	form := url.Values{}
	parameters := parametersOf(r)
	for field := range reflect.TypeFor[T]().Fields() {
		name := field.Tag.Get("json")
		values := parameters[name]
		switch {
		case len(values) == 0:
			continue
		case field.Type.Kind() == reflect.Slice:
			form[name+"[]"] = values
		case len(values) > 1:
			return *new(T), subsonic.ErrMissingParameter
		default:
			form[name] = values
		}
	}

	return withForm(r, form).Validate[T]()
}

// withForm gives a new request in the same context, since the framework has read the body of this one already. The
// limits on the body applied then.
func withForm(r *web.Request, form url.Values) *web.Request {
	request := r.Request.Clone(r.Context())
	request.Method = http.MethodPost
	request.URL.RawQuery = ""
	request.Header = http.Header{"Content-Type": {formType}}
	request.Body = io.NopCloser(strings.NewReader(form.Encode()))

	filled := web.NewRequest(request)
	filled.SetLimits(web.Limits{Body: web.NoLimit, Fields: web.NoLimit})

	return filled.WithContext(r.Context())
}

var percentSign = regexp.MustCompile(`%([0-9A-Fa-f]{2})?`)

// parseLeniently keeps a ";" and a "%" that a client didn't escape, where url.ParseQuery drops the parameter.
func parseLeniently(query string) url.Values {
	values := url.Values{}
	for pair := range strings.SplitSeq(query, "&") {
		name, value, _ := strings.Cut(pair, "=")
		values.Add(unescapeLeniently(name), unescapeLeniently(value))
	}

	return values
}

func unescapeLeniently(text string) string {
	escaped := percentSign.ReplaceAllStringFunc(text, func(sign string) string {
		if sign == "%" {
			return "%25"
		}

		return sign
	})
	unescaped, _ := url.QueryUnescape(escaped)

	return unescaped
}

// IsBlank tells a parameter given without a value, which Input leaves out, from a missing one.
func IsBlank(r *web.Request, name string) bool {
	return allParametersOf(r).Has(name) && !parametersOf(r).Has(name)
}

// parametersOf leaves out blank values.
func parametersOf(r *web.Request) url.Values {
	parameters := url.Values{}
	for name, values := range allParametersOf(r) {
		for _, value := range values {
			if value != "" {
				parameters.Add(name, value)
			}
		}
	}

	return parameters
}

// allParametersOf merges the query string with a form body, and takes "id[]" for "id".
func allParametersOf(r *web.Request) url.Values {
	parameters := url.Values{}
	for _, source := range []url.Values{parseLeniently(r.URL.RawQuery), r.PostForm} {
		for name, values := range source {
			for _, value := range values {
				parameters.Add(strings.TrimSuffix(name, "[]"), strings.TrimSpace(value))
			}
		}
	}

	return parameters
}

// CredentialsOf is empty for a credential given twice, which is then missing.
func CredentialsOf(r *web.Request) subsonic.Credentials {
	parameters := parametersOf(r)
	single := func(name string) string {
		if len(parameters[name]) != 1 {
			return ""
		}

		return parameters[name][0]
	}

	return subsonic.Credentials{
		APIKey:   single("apiKey"),
		Username: single("u"),
		Token:    single("t"),
		Salt:     single("s"),
		Password: single("p"),
	}
}
