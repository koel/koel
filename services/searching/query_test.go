package searching

import (
	"reflect"
	"testing"
)

func TestFieldsAreReadFromTheTerms(t *testing.T) {
	for terms, want := range map[string]query{
		"skid  row":              {words: "skid  row"},
		"year:1989 slave":        {words: "year:1989 slave"},
		"myartist:queen":         {words: "myartist:queen"},
		"artist:":                {fields: map[string][]string{}},
		`artist:"`:               {fields: map[string][]string{}},
		"artist: album:slave":    {fields: map[string][]string{"album": {"slave"}}},
		`"The Album: Intro"`:     {words: `"The Album: Intro"`},
		`12" mix artist:"queen"`: {words: `12" mix`, fields: map[string][]string{"artist": {"queen"}}},
		"love Artist: ":          {words: "love", fields: map[string][]string{}},
		"18 Artists: Skid Row album:Slave": {
			words:  "18",
			fields: map[string][]string{"artist": {"Skid", "Row"}, "album": {"Slave"}},
		},
		"LYRIC:“little lamb” mary": {
			words: "mary", fields: map[string][]string{"lyric": {"little lamb"}},
		},
		`lyrics:"little la`: {fields: map[string][]string{"lyric": {"little la"}}},
	} {
		t.Run(terms, func(t *testing.T) {
			if got := parseQuery(terms); !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v", got)
			}
		})
	}
}
