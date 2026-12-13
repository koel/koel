package support

import (
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func TestChineseSavedAsLatin1IsRecovered(t *testing.T) {
	encoded, err := simplifiedchinese.GB18030.NewEncoder().String("周杰伦")
	if err != nil {
		t.Fatal(err)
	}

	mojibake := make([]rune, len(encoded))
	for i := range len(encoded) {
		mojibake[i] = rune(encoded[i])
	}

	if fixed := FixTag(string(mojibake)); fixed != "周杰伦" {
		t.Errorf("the tag became %q", fixed)
	}
}

func TestOrdinaryTextIsLeftAlone(t *testing.T) {
	for _, tag := range []string{"Café del Mar", "周杰伦"} {
		if fixed := FixTag(tag); fixed != tag {
			t.Errorf("%q became %q", tag, fixed)
		}
	}
}
