package searchindex

import (
	"strings"
	"testing"
)

func TestAPhraseIsFoundInLyrics(t *testing.T) {
	for name, test := range map[string]struct{ lyrics, phrase, line string }{
		"whatever the case, accents and punctuation":   {"Où est la fête?\nÀ la CLAIRE fontaine,", "a la claire fontaine", "À la CLAIRE fontaine,"},
		"with the last word unfinished":                {"Twinkle, twinkle, little star", "twinkle little st", "Twinkle, twinkle, little star"},
		"not with another word unfinished":             {"Twinkle, twinkle, little star", "twin little star", ""},
		"with typos":                                   {"Twinkle, twinkle, little star", "twinkel litle star", "Twinkle, twinkle, little star"},
		"not with a typo in a short word":              {"The cat sat on the mat", "the bat sat", ""},
		"with two other words between":                 {"Row your little wooden boat", "your boat", "Row your little wooden boat"},
		"not with three other words between":           {"Row your little wooden boat", "row boat", ""},
		"not in another order":                         {"Baa baa black sheep", "sheep black", ""},
		"by a later word when the nearest one fails":   {"one two x two x x three", "one two three", "one two x two x x three"},
		"across lines, by the first":                   {"Early to bed\n\nand early to rise", "bed and early", "Early to bed"},
		"rather within one line than across lines":     {"All that I\nlove, you said\nI love you", "i love you", "I love you"},
		"rather without typos than by an earlier line": {"Save your love for me\nHave you ever", "have you", "Have you ever"},
		"with short forms between as one word each":    {"Now I'm sure, we'll go", "now well go", "Now I'm sure, we'll go"},
		"with an ending left out":                      {"He's got God's plan", "god plan", "He's got God's plan"},
		"not without letters":                          {"La la la", "!!!", ""},
	} {
		t.Run(name, func(t *testing.T) {
			phrase, err := PhraseOf(test.phrase)
			if err != nil {
				t.Fatal(err)
			}

			if line := phrase.FindIn(strings.Split(test.lyrics, "\n")); line != test.line {
				t.Errorf("found %q", line)
			}
		})
	}
}
