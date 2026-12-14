package searchindex

import "testing"

func TestAPhraseIsFoundInLyrics(t *testing.T) {
	for name, test := range map[string]struct {
		lyrics, phrase string
		isFound        bool
	}{
		"whatever the case, accents and punctuation": {"Où est la fête?\nÀ la CLAIRE fontaine,", "a la claire fontaine", true},
		"with the last word unfinished":              {"Twinkle, twinkle, little star", "twinkle little st", true},
		"not with another word unfinished":           {"Twinkle, twinkle, little star", "twin little star", false},
		"with typos":                                 {"Twinkle, twinkle, little star", "twinkel litle star", true},
		"not with a typo in a short word":            {"The cat sat on the mat", "the bat sat", false},
		"with two other words between":               {"Row your little wooden boat", "your boat", true},
		"not with three other words between":         {"Row your little wooden boat", "row boat", false},
		"not in another order":                       {"Baa baa black sheep", "sheep black", false},
		"by a later word when the nearest one fails": {"one two x two x x three", "one two three", true},
		"across lines":                               {"Early to bed\n\nand early to rise", "bed and early", true},
		"with short forms between as one word each":  {"Now I'm sure, we'll go", "now well go", true},
		"with an ending left out":                    {"He's got God's plan", "god plan", true},
		"not without letters":                        {"La la la", "!!!", false},
	} {
		t.Run(name, func(t *testing.T) {
			phrase, err := PhraseOf(test.phrase)
			if err != nil {
				t.Fatal(err)
			}

			if isFound := phrase.IsIn(test.lyrics); isFound != test.isFound {
				t.Errorf("found: %t", isFound)
			}
		})
	}
}
