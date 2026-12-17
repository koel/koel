package subsonicapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/web"
)

func TestXMLPutsScalarsInAttributesAndListsInElements(t *testing.T) {
	type genre struct {
		SongCount int    `json:"songCount"`
		Name      string `json:"value"`
	}

	for name, test := range map[string]struct {
		element string
		value   any
		want    string
	}{
		"scalars":        {"song", map[string]any{"isDir": false}, `<song isDir="false"></song>`},
		"escaped text":   {"song", map[string]any{"title": `A & "B"`}, `<song title="A &amp; &#34;B&#34;"></song>`},
		"a list":         {"genres", map[string]any{"genre": []genre{{3, "Rock"}, {1, ""}}}, `<genres><genre songCount="3">Rock</genre><genre songCount="1"></genre></genres>`},
		"a scalar list":  {"extension", map[string]any{"versions": []int{1, 2}}, `<extension><versions>1</versions><versions>2</versions></extension>`},
		"an empty list":  {"genres", map[string]any{"genre": []genre{}}, `<genres></genres>`},
		"an object":      {"parent", map[string]any{"child": map[string]any{}}, `<parent><child></child></parent>`},
		"album info":     {"albumInfo", map[string]any{"notes": "Good"}, `<albumInfo><notes>Good</notes></albumInfo>`},
		"an empty field": {"playlist", map[string]any{"comment": ""}, `<playlist comment=""></playlist>`},
	} {
		t.Run(name, func(t *testing.T) {
			body, err := marshalXML(test.element, test.value)
			if err != nil {
				t.Fatal(err)
			}

			if got := strings.TrimPrefix(string(body), `<?xml version="1.0" encoding="UTF-8"?>`); got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}

func TestAServerErrorKeepsItsStatusAndItsCauseToItself(t *testing.T) {
	r := web.NewRequest(httptest.NewRequest(http.MethodGet, "/rest/ping?f=json&apiKey=secret", nil))

	response := RenderError(r, errors.New("the database is gone"))

	if response.Status != http.StatusInternalServerError {
		t.Errorf("got the status %d", response.Status)
	}
	for _, private := range []string{"database", "secret"} {
		if strings.Contains(string(response.Body), private) {
			t.Errorf("the answer tells %q: %s", private, response.Body)
		}
	}
}
