package support

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/simplifiedchinese"
	unicodeencoding "golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

var frenchQuotes = strings.NewReplacer("«\u00a0", "", "\u00a0»", "")

// FixTag gives Chinese tags that a player saved as Latin-1 their text back.
func FixTag(value string) string {
	if fixed, ok := recoverFromDoubleMojibake(value); ok {
		return fixed
	}

	return value
}

// DecodeText reads a text file's bytes as UTF-8, dropping a byte order mark and converting UTF-16, GB18030 and
// Windows-1252 text.
func DecodeText(contents []byte) string {
	contents, _, _ = transform.Bytes(unicodeencoding.BOMOverride(encoding.Nop.NewDecoder()), contents)
	if utf8.Valid(contents) {
		return string(contents)
	}

	if looksLikeCJKBytes(contents) && !readsAsLatinText(latin1(contents)) {
		if decoded, err := simplifiedchinese.GB18030.NewDecoder().Bytes(contents); err == nil {
			return string(decoded)
		}
	}

	decoded, _ := charmap.Windows1252.NewDecoder().Bytes(contents)

	return string(decoded)
}

func latin1(bytes []byte) string {
	runes := make([]rune, len(bytes))
	for i, b := range bytes {
		runes[i] = rune(b)
	}

	return string(runes)
}

func recoverFromDoubleMojibake(value string) (string, bool) {
	runes := []rune(value)
	bytes := make([]byte, len(runes))
	for i, character := range runes {
		if character > 0xFF {
			return "", false
		}

		bytes[i] = byte(character)
	}

	if !looksLikeCJKBytes(bytes) || readsAsLatinText(value) {
		return "", false
	}

	decoded, err := simplifiedchinese.GB18030.NewDecoder().Bytes(bytes)
	if err != nil {
		return "", false
	}

	return string(decoded), true
}

func looksLikeCJKBytes(bytes []byte) bool {
	highCount := 0

	for i := 0; i < len(bytes); {
		if bytes[i] < 0x80 {
			i++

			continue
		}

		if i+1 >= len(bytes) || bytes[i+1] < 0x80 {
			return false
		}

		highCount += 2
		i += 2
	}

	return highCount >= 4
}

func readsAsLatinText(value string) bool {
	var word []rune

	for _, character := range frenchQuotes.Replace(value) + " " {
		if unicode.IsLetter(character) {
			word = append(word, character)

			continue
		}

		if character > unicode.MaxASCII || !isLatinWord(word) {
			return false
		}

		word = word[:0]
	}

	return true
}

func isLatinWord(word []rune) bool {
	if isASCII(word) {
		return true
	}

	if len(word) >= 4 && inRange(word[:4], 0xC0, 0xFF) || !hasASCIILetter(word) {
		return false
	}

	return isCapitalizedOrLower(word) || isUpper(word) && !hasAccentedCapitalRun(word)
}

func isCapitalizedOrLower(word []rune) bool {
	if len(word) < 2 && !unicode.IsLower(word[0]) {
		return false
	}

	for i, letter := range word {
		if !unicode.IsLower(letter) && (i > 0 || !unicode.IsUpper(letter)) {
			return false
		}
	}

	return true
}

func isUpper(word []rune) bool {
	for _, letter := range word {
		if !unicode.IsUpper(letter) {
			return false
		}
	}

	return true
}

func hasAccentedCapitalRun(word []rune) bool {
	for i := 0; i+3 <= len(word); i++ {
		if inRange(word[i:i+3], 0xC0, 0xDE) {
			return true
		}
	}

	return false
}

func hasASCIILetter(word []rune) bool {
	for _, letter := range word {
		if letter <= unicode.MaxASCII {
			return true
		}
	}

	return false
}

func isASCII(word []rune) bool {
	for _, letter := range word {
		if letter > unicode.MaxASCII {
			return false
		}
	}

	return true
}

func inRange(letters []rune, low, high rune) bool {
	for _, letter := range letters {
		if letter < low || letter > high {
			return false
		}
	}

	return true
}
