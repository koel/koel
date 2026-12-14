package searchindex

import (
	"slices"
	"testing"
)

func TestIndexedWordsHaveShortFormsWholeAndInParts(t *testing.T) {
	for text, want := range map[string][]string{
		"I'm Yours":       {"im", "yours", "i", "m"},
		"Don’t I'd've":    {"dont", "idve", "don", "t", "i", "d", "ve"},
		"L'amour o'clock": {"l", "amour", "o", "clock"},
		"Rock 'n' 'Till":  {"rock", "n", "till"},
	} {
		if words := wordsWithPartsOf(text); !slices.Equal(words, want) {
			t.Errorf("%s has the words %q, want %q", text, words, want)
		}
	}
}
