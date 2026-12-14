package searching

import (
	"regexp"
	"slices"
	"strings"
)

var (
	fieldOrQuote   = regexp.MustCompile(`(?i)(?:^|\s)(?:(artist|album|lyric)s?:(\s*"[^"]*"?)?|"[^"]*"?)`)
	straightQuotes = strings.NewReplacer("“", `"`, "”", `"`)
)

// query has the words of each field's value. A quoted value is one of them.
type query struct {
	words  string
	fields map[string][]string
}

func parseQuery(terms string) query {
	text := straightQuotes.Replace(terms)
	names := fieldOrQuote.FindAllStringSubmatchIndex(text, -1)
	names = slices.DeleteFunc(names, func(match []int) bool { return match[2] < 0 })
	if len(names) == 0 {
		return query{words: terms}
	}

	words := text[:names[0][0]]
	fields := map[string][]string{}
	for i, name := range names {
		end := len(text)
		if i+1 < len(names) {
			end = names[i+1][0]
		}

		value := strings.Fields(text[name[1]:end])
		if isQuoted := name[4] >= 0; isQuoted {
			value = []string{strings.Trim(text[name[4]:name[5]], "\" \t")}
			words += " " + text[name[1]:end]
		}

		if strings.Join(value, "") != "" {
			fields[strings.ToLower(text[name[2]:name[3]])] = value
		}
	}

	return query{words: strings.TrimSpace(words), fields: fields}
}
