package support

import (
	"testing"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/simplifiedchinese"
	unicodeencoding "golang.org/x/text/encoding/unicode"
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

func encoded(t *testing.T, text string, charset encoding.Encoding) []byte {
	t.Helper()

	bytes, err := charset.NewEncoder().Bytes([]byte(text))
	if err != nil {
		t.Fatal(err)
	}

	return bytes
}

func TestTextIsDecodedToUTF8(t *testing.T) {
	spaced := "[00:01.00]Hello\u00a0\u00a0my love\n[00:02.00]Goodbye\u00a0\u00a0my love"
	western := "[00:01.00]Garçon à la fenêtre\n[00:02.00]Où vas-tu ?"
	chinese := "[00:01.00]月亮代表我的心\n[00:02.00]你问我爱你有多深"

	for name, test := range map[string]struct {
		contents []byte
		expected string
	}{
		"UTF-8":             {[]byte(spaced), spaced},
		"UTF-8 with BOM":    {append([]byte("\xEF\xBB\xBF"), western...), western},
		"UTF-16LE with BOM": {encoded(t, chinese, unicodeencoding.UTF16(unicodeencoding.LittleEndian, unicodeencoding.UseBOM)), chinese},
		"GB18030":           {encoded(t, chinese, simplifiedchinese.GB18030), chinese},
		"Windows-1252":      {encoded(t, western, charmap.Windows1252), western},
	} {
		if decoded := DecodeText(test.contents); decoded != test.expected {
			t.Errorf("%s became %q", name, decoded)
		}
	}
}
