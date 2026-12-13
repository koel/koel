// Package models holds Koel's Eloquent-style models, which read and write the same tables as PHP Koel.
package models

import (
	"strings"

	"go.laravel.com/str"
)

// All lists every model a polymorphic type column may name.
var All = []any{Song{}, Album{}, Artist{}, Podcast{}, RadioStation{}, User{}}

// Searchable are the models with a search index.
var Searchable = []any{Song{}, Album{}, Artist{}, Podcast{}, RadioStation{}}

func newULID() string {
	return strings.ToLower(str.ULID())
}

func ensureULID(id *string) {
	if *id == "" {
		*id = newULID()
	}
}

func highestRating(ratings []Rating) int64 {
	var highest int64
	for _, rating := range ratings {
		highest = max(highest, rating.Rating)
	}

	return highest
}
