package support

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTheLeadingArticleMovesToTheEndOfTheSortTitle(t *testing.T) {
	cases := map[string]string{
		"The Song":                    "Song, The",
		"A Song":                      "Song, A",
		"An Ocean":                    "Ocean, An",
		"Los Lobos":                   "Lobos, Los",
		"Les Misérables":              "Misérables, Les",
		"the clock ticks on":          "Clock ticks on, the",
		"Theory of Everything":        "Theory of Everything",
		"A-ha":                        "A-ha",
		"The":                         "The",
		"  The Song  ":                "Song, The",
		"\u2060The Puppet\u200B King": "Puppet King, The",
	}

	for title, want := range cases {
		if got := SortTitle(title); got != want {
			t.Errorf("the sort title of %q is %q", title, got)
		}
	}
}

func TestTheSortTitleIsLimitedInLength(t *testing.T) {
	if length := utf8.RuneCountInString(SortTitle(strings.Repeat("ê", 300))); length != 191 {
		t.Errorf("the sort title is %d characters long", length)
	}
}
