package values

import (
	"fmt"
	"testing"
)

const ruleID = "9e3c4b38-6b4b-4bb0-9a43-8d4a8b8d2a01"

func ruleGroups(id, subject, operator, value string) string {
	return fmt.Sprintf(`[{"id":%q,"rules":[{"id":%s,"model":%q,"operator":%q,"value":%s}]}]`, ruleID, id, subject, operator, value)
}

func TestOnlyRulesWhoseValuesFitAreRead(t *testing.T) {
	for rule, want := range map[[3]string]bool{
		{"artist.name", "is", `["bar"]`}:                   true,
		{"artist.name", "is", `["bar", "baz"]`}:            false,
		{"artist.name", "is", `[]`}:                        false,
		{"artist.name", "<script>", `["bar"]`}:             false,
		{"foo", "contains", `["bar"]`}:                     false,
		{"created_at", "inLast", `["last week"]`}:          false,
		{"created_at", "is", `["10/05/2026"]`}:             false,
		{"year", "isGreaterThan", `["abc"]`}:               false,
		{"year", "isGreaterThan", `["2000"]`}:              true,
		{"year", "isBetween", `[2000]`}:                    false,
		{"rating", "is", `[6]`}:                            false,
		{"rating", "contains", `[3]`}:                      false,
		{"favorite", "is", `["yes"]`}:                      false,
		{"favorite", "isBetween", `[true, false]`}:         false,
		{"playlist", "is", `["Road Trip"]`}:                false,
		{"playlist", "isNot", `["` + ruleID + `"]`}:        true,
		{"tag", "is", `["Chill"]`}:                         false,
		{"tag", "isNot", `["01jgk8z3ym7x0v4d2n6q9r5s1t"]`}: true,
		{"interactions.play_count", "is", `["1.5e1"]`}:     true,
	} {
		if _, ok := ParseSmartPlaylistRuleGroups([]byte(ruleGroups(`"`+ruleID+`"`, rule[0], rule[1], rule[2]))); ok != want {
			t.Errorf("%v is valid: %v, want %v", rule, ok, want)
		}
	}
}

func TestARulesOwnIDMustBeAUUIDUnlessItIsLeftOut(t *testing.T) {
	for id, want := range map[string]bool{`"` + ruleID + `"`: true, `""`: true, `null`: true, `"bad"`: false} {
		if _, ok := ParseSmartPlaylistRuleGroups([]byte(ruleGroups(id, "title", "is", `["a"]`))); ok != want {
			t.Errorf("a rule with the ID %s is valid: %v, want %v", id, ok, want)
		}
	}
}
