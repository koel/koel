// Package support holds small helpers the models and services share.
package support

import (
	"regexp"
	"strings"

	"go.laravel.com/str"
)

const maxSortTitleLength = 191

var (
	leadingArticle = regexp.MustCompile(`(?is)^(The|A|An|El|La|Los|Las|Le|Les)\s+(.+)$`)
	invisible      = regexp.MustCompile(`\p{Cf}`)
)

// SortTitle is what songs sort by when sorted by title, "The Song" becoming "Song, The".
func SortTitle(title string) string {
	title = removeInvisibleCharacters(title)
	if match := leadingArticle.FindStringSubmatch(title); match != nil {
		title = str.UpperFirst(match[2]) + ", " + match[1]
	}

	return CleanSortTitle(title)
}

// CleanSortTitle is a sort title from a tag, kept within the column.
func CleanSortTitle(sortTitle string) string {
	return str.Take(removeInvisibleCharacters(sortTitle), maxSortTitleLength)
}

func removeInvisibleCharacters(text string) string {
	return strings.TrimSpace(invisible.ReplaceAllString(text, ""))
}
