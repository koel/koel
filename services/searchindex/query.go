package searchindex

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/analysis/analyzer/custom"
	"github.com/blevesearch/bleve/v2/analysis/analyzer/keyword"
	"github.com/blevesearch/bleve/v2/analysis/token/edgengram"
	"github.com/blevesearch/bleve/v2/analysis/tokenizer/whitespace"
	"github.com/blevesearch/bleve/v2/mapping"
	bleveSearch "github.com/blevesearch/bleve/v2/search"
	"github.com/blevesearch/bleve/v2/search/query"
	"go.laravel.com/search"
)

const (
	maxSearchedWords       = 10
	maxWholeTextBytes      = 100
	shortestWordStart      = 3
	longestWordStart       = 24
	wordsAnalyzer          = "words"
	wordStartsAnalyzer     = "word starts"
	wordStartsFilter       = "word starts"
	wordStartsSuffix       = ".starts"
	wholeTextSuffix        = ".whole"
	exactMatchScore        = 12
	startOfWordScore       = 1
	typoScore              = 0.1
	lettersForOneTypo      = 4
	lettersForTwoTypos     = 8
	lettersTooManyForTypos = 40
)

// mappingOf gives each text field its words, the starts of its words, which a word with a typo matches while it's
// being typed, and its whole text, which finds a title without any letters or digits.
func mappingOf(index *search.Index) (*mapping.IndexMappingImpl, error) {
	indexMapping := bleve.NewIndexMapping()

	if err := indexMapping.AddCustomTokenFilter(wordStartsFilter, map[string]any{
		"type": edgengram.Name, "min": float64(shortestWordStart), "max": float64(longestWordStart),
	}); err != nil {
		return nil, err
	}

	if err := indexMapping.AddCustomAnalyzer(wordsAnalyzer, map[string]any{
		"type": custom.Name, "tokenizer": whitespace.Name,
	}); err != nil {
		return nil, err
	}

	if err := indexMapping.AddCustomAnalyzer(wordStartsAnalyzer, map[string]any{
		"type": custom.Name, "tokenizer": whitespace.Name, "token_filters": []any{wordStartsFilter},
	}); err != nil {
		return nil, err
	}

	document := bleve.NewDocumentStaticMapping()
	for _, field := range index.Text() {
		document.AddFieldMappingsAt(field.Column, textMapping(field.Column, wordsAnalyzer))
		document.AddFieldMappingsAt(field.Column+wordStartsSuffix, textMapping(field.Column+wordStartsSuffix, wordStartsAnalyzer))
		document.AddFieldMappingsAt(field.Column+wholeTextSuffix, textMapping(field.Column+wholeTextSuffix, keyword.Name))
	}
	indexMapping.DefaultMapping = document

	return indexMapping, nil
}

func textMapping(name, analyzer string) *mapping.FieldMapping {
	field := bleve.NewTextFieldMapping()
	field.Name = name
	field.Analyzer = analyzer
	field.Store = false
	field.IncludeInAll = false
	field.IncludeTermVectors = false
	field.DocValues = false

	return field
}

func storedFieldsOf(index *search.Index, document search.Document) map[string]any {
	stored := map[string]any{}
	for _, field := range index.Text() {
		text, _ := document.Values[field.Column].(string)
		words := strings.Join(wordsOf(text), " ")
		stored[field.Column] = words
		stored[field.Column+wordStartsSuffix] = words
		if whole := wholeTextOf(text); len(whole) <= maxWholeTextBytes {
			stored[field.Column+wholeTextSuffix] = whole
		}
	}

	return stored
}

func wholeTextOf(text string) string {
	return strings.ToLower(strings.TrimSpace(text))
}

// queryFor finds the documents with every word of the terms in any of their text fields.
func queryFor(index *search.Index, terms string) query.Query {
	if strings.TrimSpace(terms) == "" {
		return bleve.NewMatchAllQuery()
	}

	words := wordsOf(terms)
	if len(words) == 0 {
		return wholeTextQuery(index, wholeTextOf(terms))
	}
	words = words[:min(len(words), maxSearchedWords)]

	matches := make([]query.Query, len(words))
	for i, word := range words {
		matches[i] = wordQuery(index, word, i == len(words)-1)
	}

	return bleve.NewConjunctionQuery(matches...)
}

func wholeTextQuery(index *search.Index, text string) query.Query {
	var matches []query.Query
	for _, field := range index.Text() {
		match := bleve.NewTermQuery(text)
		match.SetField(field.Column + wholeTextSuffix)
		match.SetBoost(float64(field.Weight))
		matches = append(matches, match)
	}

	return bleve.NewDisjunctionQuery(matches...)
}

// wordQuery matches the last word as the start of a word too, since it may not be finished. An exact match scores
// more than the other matches in fields that weigh as much, however rare the words those find.
func wordQuery(index *search.Index, word string, isLast bool) query.Query {
	var matches []query.Query
	for _, field := range index.Text() {
		weight := float64(field.Weight)

		exact := bleve.NewTermQuery(word)
		exact.SetField(field.Column)
		matches = append(matches, scoredAs(exact, func(relevance float64) float64 {
			return weight * (exactMatchScore + relevance/(1+relevance))
		}))

		searched := field.Column
		if isLast {
			start := bleve.NewPrefixQuery(word)
			start.SetField(field.Column)
			matches = append(matches, scoredAs(start, func(float64) float64 { return weight * startOfWordScore }))
			searched += wordStartsSuffix
		}

		if typos := typosForgivenIn(word); typos > 0 {
			near := bleve.NewFuzzyQuery(word)
			near.SetField(searched)
			near.SetFuzziness(typos)
			matches = append(matches, scoredAs(near, func(float64) float64 { return weight * typoScore }))
		}
	}

	return bleve.NewDisjunctionQuery(matches...)
}

func scoredAs(matches query.Query, score func(relevance float64) float64) query.Query {
	return query.NewCustomScoreQueryWithScorer(matches, func(_ context.Context, hit *bleveSearch.DocumentMatch) (float64, error) {
		return score(hit.Score), nil
	}, nil, nil)
}

func typosForgivenIn(word string) int {
	switch letters := utf8.RuneCountInString(word); {
	case letters < lettersForOneTypo, letters >= lettersTooManyForTypos:
		return 0
	case letters < lettersForTwoTypos:
		return 1
	default:
		return 2
	}
}
