package values

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"math"
	"strconv"
	"strings"
	"time"
	"uuid"

	"app/enums"
)

type SmartPlaylistRuleGroup struct {
	ID    string              `json:"id"`
	Rules []SmartPlaylistRule `json:"rules"`
}

type SmartPlaylistRule struct {
	ID       string                      `json:"id"`
	Model    enums.SmartPlaylistModel    `json:"model"`
	Operator enums.SmartPlaylistOperator `json:"operator"`
	Value    []jsontext.Value            `json:"value"`
}

// ParseSmartPlaylistRuleGroups reads stored rule groups, or reports false when they can't be read, as PHP's cast
// gives null then.
func ParseSmartPlaylistRuleGroups(stored []byte) ([]SmartPlaylistRuleGroup, bool) {
	var groups []SmartPlaylistRuleGroup
	if err := json.Unmarshal(stored, &groups); err != nil || groups == nil {
		return nil, false
	}

	for i := range groups {
		if _, err := uuid.Parse(groups[i].ID); err != nil {
			return nil, false
		}

		for j := range groups[i].Rules {
			rule := &groups[i].Rules[j]
			if rule.ID == "" {
				rule.ID = uuid.New().String()
			}

			if !rule.IsValid() {
				return nil, false
			}
		}
	}

	return groups, true
}

func (rule SmartPlaylistRule) IsValid() bool {
	valueCount := 1
	if rule.Operator.TakesTwoValues() {
		valueCount = 2
	}

	if !rule.Model.IsKnown() || !rule.Operator.IsKnown() || !rule.Model.SupportsOperator(rule.Operator) || len(rule.Value) != valueCount {
		return false
	}

	for _, value := range rule.Value {
		if !rule.accepts(value) {
			return false
		}
	}

	return true
}

func (rule SmartPlaylistRule) accepts(value jsontext.Value) bool {
	if rule.Operator.TakesDayCount() {
		return isIntegerish(value)
	}

	switch rule.Model {
	case enums.SmartRating:
		number, ok := numberOf(value)

		return isIntegerish(value) && ok && number >= 0 && number <= 5
	case enums.SmartFavorite:
		return value.Kind() == 't' || value.Kind() == 'f'
	case enums.SmartPlaylist:
		text, ok := textOf(value)
		_, err := uuid.Parse(text)

		return ok && err == nil
	}

	if rule.Model.IsDate() {
		text, ok := textOf(value)
		_, err := time.Parse(time.DateOnly, text)

		return ok && err == nil
	}

	if rule.Model.IsNumeric() {
		if value.Kind() == '0' {
			return true
		}

		text, ok := textOf(value)
		_, err := strconv.ParseFloat(strings.TrimSpace(text), 64)

		return ok && err == nil
	}

	return value.Kind() == '"'
}

func textOf(value jsontext.Value) (string, bool) {
	if value.Kind() != '"' {
		return "", false
	}

	var text string

	return text, json.Unmarshal(value, &text) == nil
}

func numberOf(value jsontext.Value) (float64, bool) {
	text := string(value)
	if value.Kind() == '"' {
		var ok bool
		if text, ok = textOf(value); !ok {
			return 0, false
		}
	} else if value.Kind() != '0' {
		return 0, false
	}

	number, err := strconv.ParseFloat(text, 64)

	return number, err == nil
}

func isIntegerish(value jsontext.Value) bool {
	number, ok := numberOf(value)

	return ok && number == math.Trunc(number)
}

type SmartPlaylistLimit struct {
	Value int64                        `json:"value"`
	Unit  enums.SmartPlaylistLimitUnit `json:"unit"`
}

// SongCount is the song count a limit in songs keeps.
func (limit SmartPlaylistLimit) SongCount() (int64, bool) {
	if limit.Unit != enums.LimitSongs {
		return 0, false
	}

	return max(limit.Value, 0), true
}

// Seconds is the total length a time limit keeps.
func (limit SmartPlaylistLimit) Seconds() (float64, bool) {
	switch limit.Unit {
	case enums.LimitMinutes:
		return float64(limit.Value) * 60, true
	case enums.LimitHours:
		return float64(limit.Value) * 3600, true
	default:
		return 0, false
	}
}
