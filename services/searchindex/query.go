package searchindex

import (
	"context"
	"fmt"
	"slices"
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

	"app/models"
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
	neighborsScore         = 100
	lettersForOneTypo      = 4
	lettersForTwoTypos     = 8
	lettersTooManyForTypos = 40
)

// mappingOf gives each text field its words, the starts of its words, which a word with a typo matches while it's
// being typed, and its whole text, which finds a title without any letters or digits.
// A long text, tagged fulltext, has its words only.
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
		words := textMapping(field.Column, wordsAnalyzer)
		document.AddFieldMappingsAt(field.Column, words)
		if field.Match == search.FullText {
			words.IncludeTermVectors = true

			continue
		}

		document.AddFieldMappingsAt(field.Column+wordStartsSuffix, textMapping(field.Column+wordStartsSuffix, wordStartsAnalyzer))
		document.AddFieldMappingsAt(field.Column+wholeTextSuffix, textMapping(field.Column+wholeTextSuffix, keyword.Name))
	}
	for _, field := range filterFieldsOf(index) {
		document.AddFieldMappingsAt(field.Column, textMapping(field.Column, keyword.Name))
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
		words := strings.Join(wordsWithPartsOf(text), " ")
		stored[field.Column] = words
		stored[field.Column+wordStartsSuffix] = words
		if whole := wholeTextOf(text); len(whole) <= maxWholeTextBytes {
			stored[field.Column+wholeTextSuffix] = whole
		}
	}
	for _, field := range filterFieldsOf(index) {
		stored[field.Column] = fmt.Sprint(document.Values[field.Column])
	}

	return stored
}

func filterFieldsOf(index *search.Index) []search.Field {
	return slices.DeleteFunc(slices.Clone(index.Fields), func(field search.Field) bool { return !field.Filter })
}

// filterQueryFor keeps the documents whose field is one of each filter's values, and is nil without filters.
func filterQueryFor(filters []search.Filter) (query.Query, error) {
	if len(filters) == 0 {
		return nil, nil
	}

	kept := bleve.NewConjunctionQuery()
	for _, filter := range filters {
		if filter.Op != search.In {
			return nil, fmt.Errorf("the search indexes filter with WhereIn only, not with %s", filter.Op)
		}

		matches := bleve.NewDisjunctionQuery()
		for _, value := range filter.Values {
			match := bleve.NewTermQuery(fmt.Sprint(value))
			match.SetField(filter.Column)
			matches.AddQuery(match)
		}
		kept.AddQuery(matches)
	}

	return kept, nil
}

func wholeTextOf(text string) string {
	return strings.ToLower(strings.TrimSpace(text))
}

func searchedFields(index *search.Index, request search.Request) []search.Field {
	searched, choosesFields := request.Options[models.SearchedFields].([]string)

	return slices.DeleteFunc(index.Text(), func(field search.Field) bool { return choosesFields && !slices.Contains(searched, field.Column) })
}

// queryFor finds the documents with every word of the terms in any of the fields.
func queryFor(fields []search.Field, terms string) query.Query {
	if strings.TrimSpace(terms) == "" {
		return bleve.NewMatchAllQuery()
	}

	words := wordsOf(terms)
	if len(words) == 0 {
		return wholeTextQuery(fields, wholeTextOf(terms))
	}
	words = words[:min(len(words), maxSearchedWords)]

	matches := make([]query.Query, len(words))
	for i := range words {
		matches[i] = wordQuery(fields, words, i)
	}

	return bleve.NewConjunctionQuery(matches...)
}

func wholeTextQuery(fields []search.Field, text string) query.Query {
	var matches []query.Query
	for _, field := range fields {
		match := bleve.NewTermQuery(text)
		match.SetField(field.Column + wholeTextSuffix)
		match.SetBoost(float64(field.Weight))
		matches = append(matches, match)
	}

	return bleve.NewDisjunctionQuery(matches...)
}

// wordQuery matches the last word as the start of a word too, since it may not be finished. An exact match scores
// more than the other matches in fields that weigh as much, however rare the words those find.
// In a long text, a word right after the one before it in the terms scores most.
func wordQuery(fields []search.Field, words []string, i int) query.Query {
	word, isLast := words[i], i == len(words)-1
	var matches []query.Query
	for _, field := range fields {
		weight := float64(field.Weight)

		exact := bleve.NewTermQuery(word)
		exact.SetField(field.Column)
		matches = append(matches, scoredAs(exact, func(relevance float64) float64 {
			return weight * (exactMatchScore + relevance/(1+relevance))
		}))

		if field.Match == search.FullText && i > 0 {
			neighbors := bleve.NewPhraseQuery(words[i-1:i+1], field.Column)
			matches = append(matches, scoredAs(neighbors, func(float64) float64 { return weight * neighborsScore }))
		}

		searched := field.Column
		if isLast {
			start := bleve.NewPrefixQuery(word)
			start.SetField(field.Column)
			matches = append(matches, scoredAs(start, func(float64) float64 { return weight * startOfWordScore }))
			if field.Match != search.FullText {
				searched += wordStartsSuffix
			}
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
