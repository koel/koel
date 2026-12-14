package searchindex

import (
	"cmp"
	"strings"

	"github.com/blevesearch/vellum/levenshtein"
)

// maxWordsApart is how far a word of a phrase may be from the one before it, so up to two others fit between.
const maxWordsApart = 3

// HasSeveralWords counts a word with an apostrophe as one.
func HasSeveralWords(text string) bool {
	return len(wordsOf(strings.NewReplacer("'", "", "’", "").Replace(text))) > 1
}

// Phrase is words to find close together and in the same order. They may have typos, and the last may be unfinished.
type Phrase struct {
	words []string
	typos []*levenshtein.DFA
}

func PhraseOf(terms string) (Phrase, error) {
	words := wordsOf(terms)
	words = words[:min(len(words), maxSearchedWords)]
	phrase := Phrase{words: words, typos: make([]*levenshtein.DFA, len(words))}
	for i, word := range words {
		typos := uint8(typosForgivenIn(word))
		builder, err := levenshtein.NewLevenshteinAutomatonBuilder(typos, true)
		if err != nil {
			return phrase, err
		}

		if phrase.typos[i], err = builder.BuildDfa(word, typos); err != nil {
			return phrase, err
		}
	}

	return phrase, nil
}

func (phrase Phrase) matches(i int, word string, forgivesTypos bool) bool {
	if !forgivesTypos {
		return word == phrase.words[i] || i == len(phrase.words)-1 && strings.HasPrefix(word, phrase.words[i])
	}
	isNear, _ := phrase.typos[i].MatchAndDistance(word)

	return isNear || phrase.matches(i, word, false)
}

// FindIn gives the line with the phrase, or else the line in which it starts, or nothing. It prefers one without typos.
func (phrase Phrase) FindIn(lines []string) string {
	return cmp.Or(phrase.findIn(lines, wordsOf), phrase.findIn(lines, wordPartsOf))
}

func (phrase Phrase) findIn(lines []string, split func(line string) []string) string {
	loosest := phrase.findAcross(lines, split, 0, true)
	if loosest == "" {
		return ""
	}

	return cmp.Or(
		phrase.findAcross(lines, split, maxWordsApart, false),
		phrase.findAcross(lines, split, 0, false),
		phrase.findAcross(lines, split, maxWordsApart, true),
		loosest,
	)
}

func (phrase Phrase) findAcross(lines []string, split func(line string) []string, wordsBetweenLines int, forgivesTypos bool) string {
	var words, lineOfWord []string
	for _, line := range lines {
		for _, word := range split(line) {
			words, lineOfWord = append(words, word), append(lineOfWord, line)
		}
		between := make([]string, wordsBetweenLines)
		words, lineOfWord = append(words, between...), append(lineOfWord, between...)
	}

	var lineOfPhraseEndingAt []string
	for i := range phrase.words {
		previous := lineOfPhraseEndingAt
		lineOfPhraseEndingAt = make([]string, len(words))
		for j, word := range words {
			line := lineOfWord[j]
			if i > 0 {
				line = cmp.Or(previous[max(j-maxWordsApart, 0):j]...)
			}

			if line != "" && phrase.matches(i, word, forgivesTypos) {
				lineOfPhraseEndingAt[j] = line
			}
		}
	}

	return cmp.Or(lineOfPhraseEndingAt...)
}
