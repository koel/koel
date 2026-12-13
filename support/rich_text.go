package support

import (
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

var (
	richTextPolicy  = newRichTextPolicy()
	plainTextPolicy = bluemonday.StrictPolicy()
)

func newRichTextPolicy() *bluemonday.Policy {
	policy := bluemonday.NewPolicy()
	policy.AllowElements("p", "br", "strong", "b", "em", "i", "u", "s", "h2", "h3", "ul", "ol", "li")
	policy.AllowAttrs("href").OnElements("a")
	policy.AllowNoAttrs().OnElements("a")
	policy.AllowURLSchemes("http", "https", "mailto")
	policy.AllowRelativeURLs(true)

	return policy
}

// SanitizeRichText keeps the markup a description may use, or gives nil for markup without any text.
func SanitizeRichText(html string) *string {
	sanitized := strings.TrimSpace(richTextPolicy.Sanitize(html))
	if strings.TrimSpace(plainTextPolicy.Sanitize(sanitized)) == "" {
		return nil
	}

	return &sanitized
}
