package searchindex

import (
	"strings"
	"unicode"

	"github.com/blevesearch/bleve/v2/analysis/char/asciifolding"
	"golang.org/x/text/unicode/norm"
)

var folding = asciifolding.New()

// Chinese and Japanese write words without spaces between them.
var unspacedScripts = []*unicode.RangeTable{unicode.Han, unicode.Hiragana, unicode.Katakana}

// wordsOf splits the text at everything but letters and digits, without case or accents. A run of Chinese or Japanese
// becomes pairs of neighboring characters, so any part of it matches.
func wordsOf(text string) []string {
	text = string(folding.Filter([]byte(norm.NFKC.String(text))))

	var words []string
	for _, run := range strings.FieldsFunc(strings.ToLower(text), isSeparator) {
		words = append(words, splitUnspacedScripts([]rune(run))...)
	}

	return words
}

func isSeparator(character rune) bool {
	return !unicode.IsLetter(character) && !unicode.IsNumber(character) && !unicode.IsMark(character)
}

func splitUnspacedScripts(run []rune) []string {
	var words []string
	for start := 0; start < len(run); {
		unspaced := isUnspaced(run[start])
		end := start + 1
		for end < len(run) && isUnspaced(run[end]) == unspaced {
			end++
		}

		if unspaced {
			words = append(words, pairsOf(run[start:end])...)
		} else {
			words = append(words, string(run[start:end]))
		}
		start = end
	}

	return words
}

// isUnspaced includes the mark that prolongs a kana, which belongs to no single script.
func isUnspaced(character rune) bool {
	return character == 'ー' || unicode.In(character, unspacedScripts...)
}

func pairsOf(characters []rune) []string {
	if len(characters) == 1 {
		return []string{string(characters)}
	}

	pairs := make([]string, len(characters)-1)
	for i := range pairs {
		pairs[i] = string(characters[i : i+2])
	}

	return pairs
}
