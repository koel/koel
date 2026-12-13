package values

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"regexp"
	"strconv"
	"strings"
)

// The casts below read loosely typed JSON as PHP Koel does.

// LooseInt is 0 for null, and for text that starts with no number.
func LooseInt(value any) int64 {
	return int64(looseFloat(value))
}

func looseFloat(value any) float64 {
	switch value := value.(type) {
	case bool:
		if value {
			return 1
		}
	case float64:
		return value
	case string:
		return leadingNumber(value)
	case []any:
		return min(float64(len(value)), 1)
	case map[string]any:
		return min(float64(len(value)), 1)
	}

	return 0
}

var leadingNumberPattern = regexp.MustCompile(`^[ \t\n\r\v\f]*([+-]?(?:\d+\.?\d*|\.\d+))`)

func leadingNumber(text string) float64 {
	match := leadingNumberPattern.FindStringSubmatch(text)
	if match == nil {
		return 0
	}

	number, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0
	}

	return number
}

func looseBool(value any) bool {
	switch value := value.(type) {
	case bool:
		return value
	case float64:
		return value == 1
	case string:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "1", "true", "on", "yes":
			return true
		}
	}

	return false
}

// IsTruthyJSON reports whether PHP counts the JSON value as true, and false without a value.
func IsTruthyJSON(encoded jsontext.Value) bool {
	var value any
	if err := json.Unmarshal(encoded, &value); err != nil {
		return false
	}

	if text, ok := value.(string); ok {
		return text != "" && text != "0"
	}

	return looseFloat(value) != 0
}
