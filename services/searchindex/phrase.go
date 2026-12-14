package searchindex

import (
	"slices"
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

func (phrase Phrase) matches(i int, word string) bool {
	isNear, _ := phrase.typos[i].MatchAndDistance(word)

	return isNear || i == len(phrase.words)-1 && strings.HasPrefix(word, phrase.words[i])
}

func (phrase Phrase) IsIn(text string) bool {
	return phrase.isAmong(wordsOf(text)) || phrase.isAmong(wordPartsOf(text))
}

func (phrase Phrase) isAmong(words []string) bool {
	var endsAt []bool
	for i := range phrase.words {
		previous := endsAt
		endsAt = make([]bool, len(words))
		for j, word := range words {
			isNearPrevious := i == 0 || slices.Contains(previous[max(j-maxWordsApart, 0):j], true)
			endsAt[j] = isNearPrevious && phrase.matches(i, word)
		}
	}

	return slices.Contains(endsAt, true)
}
