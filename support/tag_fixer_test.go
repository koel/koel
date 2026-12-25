package support

import (
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func savedAsLatin1(t *testing.T, text string) string {
	t.Helper()

	encoded, err := simplifiedchinese.GB18030.NewEncoder().String(text)
	if err != nil {
		t.Fatal(err)
	}

	mojibake := make([]rune, len(encoded))
	for i := range len(encoded) {
		mojibake[i] = rune(encoded[i])
	}

	return string(mojibake)
}

func TestChineseSavedAsLatin1IsRecovered(t *testing.T) {
	for _, text := range []string{"周杰伦", "忐忑", "HAYA乐团", "音乐殿堂MusicPalace", "忐忑remix"} {
		if fixed := FixTag(savedAsLatin1(t, text)); fixed != text {
			t.Errorf("%q became %q", text, fixed)
		}
	}
}

func TestOrdinaryTextIsLeftAlone(t *testing.T) {
	for _, tag := range []string{
		"Café del Mar",
		"周杰伦",
		"Väärään aikaan",
		"Jäääär",
		"De Coração pra Coração",
		"Süße Grüße",
		"DE CORAÇÃO PRA CORAÇÃO",
		"Motet «\u00a0Jesu, meine Freude\u00a0»",
	} {
		if fixed := FixTag(tag); fixed != tag {
			t.Errorf("%q became %q", tag, fixed)
		}
	}
}
