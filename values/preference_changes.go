package values

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strings"
)

var protectedPreferences = []string{"equalizer_presets", "lastfm_session_key", "listenbrainz_token"}

// StoredPreferences is what users.preferences holds, next to keys Koel doesn't know.
type StoredPreferences = map[string]jsontext.Value

// CustomPreference is a preference Koel doesn't know itself. Cast turns a stored or submitted value into the
// preference's, or refuses it.
type CustomPreference struct {
	Default any
	Cast    func(value any) (any, bool)
}

type CustomPreferences map[string]CustomPreference

// BooleanPreference takes any value, cast as PHP casts it to a boolean.
func BooleanPreference(fallback bool) CustomPreference {
	return CustomPreference{Default: fallback, Cast: func(value any) (any, bool) { return looseBool(value), true }}
}

// ValuesIn is each custom preference's stored value, or its default.
func (custom CustomPreferences) ValuesIn(stored StoredPreferences) map[string]any {
	preferences := decodePreferences(stored)
	found := make(map[string]any, len(custom))
	for key, preference := range custom {
		found[key] = preference.Default
		if value, ok := preferences[key]; ok {
			if cast, ok := preference.Cast(value); ok {
				found[key] = cast
			}
		}
	}

	return found
}

// IsCustomizable reports whether the user may set the preference directly.
func (custom CustomPreferences) IsCustomizable(key string) bool {
	if _, isCustom := custom[key]; isCustom {
		return true
	}

	known, err := encodePreferences(UserPreferences{})
	_, isKnown := known[key]

	return err == nil && isKnown && !slices.Contains(protectedPreferences, key)
}

type InvalidPreferenceError struct{ key string }

func (err *InvalidPreferenceError) Error() string {
	return fmt.Sprintf("Invalid value for the %s preference.", err.key)
}

// Set gives what to store once the preference has the value. Null brings the default back.
func (custom CustomPreferences) Set(
	stored StoredPreferences,
	key string,
	value any,
	defaultTranscodeQuality int,
) (StoredPreferences, error) {
	if !custom.accepts(key, value) {
		return nil, &InvalidPreferenceError{key}
	}

	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	changed := maps.Clone(stored)
	if changed == nil {
		changed = StoredPreferences{}
	}
	changed[key] = encoded

	return ParseUserPreferences(changed, defaultTranscodeQuality).StoredOver(changed)
}

func (custom CustomPreferences) accepts(key string, value any) bool {
	if value == nil {
		return true
	}

	if preference, isCustom := custom[key]; isCustom {
		_, ok := preference.Cast(value)

		return ok
	}

	return acceptsPreference(key, value)
}

// acceptsPreference runs the checks PHP runs on a submitted value. Values of the other preferences are cast to what
// they can be.
func acceptsPreference(key string, value any) bool {
	if choices, ok := preferenceChoices[key]; ok {
		text, isText := value.(string)

		return isText && slices.Contains(choices, text)
	}

	switch key {
	case "albums_sort_order", "artists_sort_order", "genres_sort_order", "podcasts_sort_order", "radio_stations_sort_order":
		order, isText := value.(string)

		return isText && (strings.EqualFold(order, "asc") || strings.EqualFold(order, "desc"))
	case "music_playback_speed", "podcast_playback_speed":
		return slices.Contains(playbackSpeeds, looseFloat(value))
	case "crossfade_duration":
		duration := LooseInt(value)

		return duration >= 0 && duration <= maxCrossfadeDuration
	default:
		return true
	}
}

// StoredOver writes every preference over what was stored, keeping the keys Koel doesn't know.
func (preferences UserPreferences) StoredOver(stored StoredPreferences) (StoredPreferences, error) {
	known, err := encodePreferences(preferences)
	if err != nil {
		return nil, err
	}

	merged := maps.Clone(stored)
	if merged == nil {
		return known, nil
	}
	maps.Copy(merged, known)

	return merged, nil
}

func encodePreferences(preferences UserPreferences) (StoredPreferences, error) {
	encoded, err := json.Marshal(preferences)
	if err != nil {
		return nil, err
	}

	var stored StoredPreferences

	return stored, json.Unmarshal(encoded, &stored)
}
