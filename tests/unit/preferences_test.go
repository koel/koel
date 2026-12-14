package unit_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"

	"app/values"
)

func TestStoredPreferencesAreReadAsPHPReadsThem(t *testing.T) {
	for _, scenario := range []struct{ key, stored, want string }{
		{"volume", `"7.5"`, `7.5`},
		{"volume", `null`, `7`},
		{"repeat_mode", `"SHUFFLE"`, `"NO_REPEAT"`},
		{"repeat_mode", `"REPEAT_ONE"`, `"REPEAT_ONE"`},
		{"albums_view_mode", `"thumbnails"`, `"grid"`},
		{"albums_view_mode", `"list"`, `"table"`},
		{"albums_sort_order", `"DESC"`, `"desc"`},
		{"albums_sort_order", `"sideways"`, `"asc"`},
		{"albums_sort_field", `"unknown"`, `"name"`},
		{"make_uploads_public", `"on"`, `true`},
		{"include_public_media", `"0"`, `false`},
		{"include_public_media", `null`, `true`},
		{"show_listen_together_glow", `null`, `true`},
		{"crossfade_duration", `"5 seconds"`, `5`},
		{"crossfade_duration", `99`, `0`},
		{"music_playback_speed", `3`, `1`},
		{"active_extra_panel_tab", `"Settings"`, `null`},
		{"active_extra_panel_tab", `"Lyrics"`, `"Lyrics"`},
		{"home_blocks_order", `["random-songs", 42, null, ["nested"]]`, `["random-songs"]`},
		{"home_blocks_order", `"random-songs"`, `[]`},
	} {
		preferences := values.ParseUserPreferences(map[string]jsontext.Value{scenario.key: jsontext.Value(scenario.stored)}, 128)

		encoded, err := json.Marshal(preferences)
		if err != nil {
			t.Fatal(err)
		}

		var fields map[string]jsontext.Value
		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}

		if got := string(fields[scenario.key]); got != scenario.want {
			t.Errorf("%s stored as %s is %s, want %s", scenario.key, scenario.stored, got, scenario.want)
		}
	}
}

func TestEqualizerPresetsAreReadWhenTheyAreWhole(t *testing.T) {
	const rock = `{"id": "rock", "name": "Rock", "preamp": "1.5", "gains": [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]}`

	preferences := values.ParseUserPreferences(map[string]jsontext.Value{
		"equalizer":         jsontext.Value(rock),
		"equalizer_presets": jsontext.Value(`[` + rock + `, {"id": "flat", "name": "Flat", "preamp": 0, "gains": [0]}]`),
	}, 128)

	if preset := preferences.CurrentEqualizerPreset; preset.Name == nil || *preset.Name != "Rock" || preset.Preamp != 1.5 || preset.Gains[9] != 10 {
		t.Errorf("the preset under its old key is %+v", preset)
	}

	if len(preferences.EqualizerPresets) != 1 {
		t.Errorf("%d saved presets are whole, want 1", len(preferences.EqualizerPresets))
	}

	broken := values.ParseUserPreferences(map[string]jsontext.Value{"current_equalizer_preset": jsontext.Value(`{"gains": []}`)}, 128)
	if name := broken.CurrentEqualizerPreset.Name; name == nil || *name != "Default" {
		t.Errorf("a broken preset became %v", name)
	}
}
