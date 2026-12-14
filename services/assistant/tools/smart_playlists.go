package tools

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"strings"
	"uuid"

	"app/enums"
	"app/repositories"
	"app/services/assistant/actions"
	"app/services/playlists"
	"app/values"
)

const smartPlaylistDescription = `Create a smart playlist with auto-updating rules. Use this when the user wants to create a playlist that automatically includes songs matching certain criteria. Available models: title, album.name, artist.name, genre, year, interactions.play_count, interactions.last_played_at, length (in seconds), created_at, updated_at. Available operators for text fields: is, isNot, contains, notContain, beginsWith, endsWith. Available operators for number fields: is, isNot, isGreaterThan, isLessThan, isBetween. Available operators for date fields: is, isNot, inLast (value in days), notInLast (value in days), isBetween. Rules within a group use AND logic. Multiple groups use OR logic. Values are always string arrays: ["value"] for most operators, ["min", "max"] for isBetween.`

const validChoices = "Valid models: album.name, artist.name, created_at, updated_at, favorite, genre, interactions.last_played_at, length, interactions.play_count, playlist, rating, title, interactions.user_id, year. Valid operators: is, isNot, contains, notContain, isBetween, isGreaterThan, isLessThan, beginsWith, endsWith, inLast, notInLast, isNotBetween"

type smartPlaylistInput struct {
	Name       string           `json:"name" description:"The playlist name"`
	RuleGroups []ruleGroupInput `json:"rule_groups" description:"Array of rule groups (OR logic between groups, AND within each group). Must have at least one group with at least one rule."`
}

type ruleGroupInput struct {
	Rules []ruleInput `json:"rules"`
}

type ruleInput struct {
	Model    enums.SmartPlaylistModel    `json:"model" description:"The field to filter on. Must be one of: album.name, artist.name, created_at, updated_at, favorite, genre, interactions.last_played_at, length, interactions.play_count, playlist, rating, title, interactions.user_id, year"`
	Operator enums.SmartPlaylistOperator `json:"operator" description:"The comparison operator. Must be one of: is, isNot, contains, notContain, isBetween, isGreaterThan, isLessThan, beginsWith, endsWith, inLast, notInLast, isNotBetween"`
	Value    []string                    `json:"value" description:"The filter value(s) as strings. Use [\"value\"] for single values, [\"min\", \"max\"] for isBetween."`
}

func (prompt *Prompt) createSmartPlaylist(ctx context.Context, input smartPlaylistInput) (string, error) {
	if strings.TrimSpace(input.Name) == "" {
		return playlistNeedsName, nil
	}

	if len(input.RuleGroups) == 0 || len(input.RuleGroups[0].Rules) == 0 {
		return fmt.Sprintf("Error: rule_groups must contain at least one group with at least one rule. Each rule needs model, operator, and value. %s.", validChoices), nil
	}

	groups, ok := input.parseRuleGroups()
	if !ok {
		return fmt.Sprintf("Error creating rules: the rules are invalid. %s. Values must be non-empty string arrays with 1-2 elements.", validChoices), nil
	}

	user := prompt.Viewer.User
	created, err := playlists.Create(ctx, user, playlists.Details{Name: input.Name, RuleGroups: groups}, playlists.Selection{}, nil)
	if err != nil {
		return "", err
	}

	playlist, err := repositories.GetPlaylistForUser(ctx, user, created.ID)
	if err != nil {
		return "", err
	}
	prompt.Action = actions.CreateSmartPlaylist{Playlist: playlist}

	return fmt.Sprintf(`Smart playlist "%s" created successfully.`, playlist.Name), nil
}

func (input smartPlaylistInput) parseRuleGroups() ([]values.SmartPlaylistRuleGroup, bool) {
	groups := make([]map[string]any, len(input.RuleGroups))
	for i, group := range input.RuleGroups {
		rules := make([]map[string]any, len(group.Rules))
		for j, rule := range group.Rules {
			rules[j] = map[string]any{"model": rule.Model, "operator": rule.Operator, "value": rule.values()}
		}
		groups[i] = map[string]any{"id": uuid.New().String(), "rules": rules}
	}

	encoded, err := json.Marshal(groups)
	if err != nil {
		return nil, false
	}

	return values.ParseSmartPlaylistRuleGroups(encoded)
}

// values turns the texts of a favorite rule into the booleans that such a rule takes.
func (rule ruleInput) values() []any {
	converted := make([]any, len(rule.Value))
	for i, value := range rule.Value {
		converted[i] = value
		if rule.Model != enums.SmartFavorite {
			continue
		}

		switch strings.ToLower(value) {
		case "1", "true", "on", "yes":
			converted[i] = true
		case "0", "false", "off", "no", "":
			converted[i] = false
		}
	}

	return converted
}
