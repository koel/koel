package values

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
	"strings"
)

const (
	fallbackTranscodeQuality = 128
	maxCrossfadeDuration     = 15
)

var (
	transcodeQualities = []int64{64, 96, 128, 192, 256, 320}
	playbackSpeeds     = []float64{0.75, 1, 1.25, 1.5, 1.75, 2}

	viewModes = []string{"grid", "thumbnails", "table", "list"}

	preferenceChoices = map[string][]string{
		"repeat_mode":               {"NO_REPEAT", "REPEAT_ALL", "REPEAT_ONE"},
		"albums_view_mode":          viewModes,
		"artists_view_mode":         viewModes,
		"radio_stations_view_mode":  viewModes,
		"albums_sort_field":         {"name", "artist_name", "year", "created_at", "length", "rating", "favorite"},
		"artists_sort_field":        {"name", "created_at", "rating", "favorite"},
		"genres_sort_field":         {"name", "song_count"},
		"podcasts_sort_field":       {"title", "last_played_at", "subscribed_at", "author"},
		"radio_stations_sort_field": {"name", "created_at", "favorite"},
		"active_extra_panel_tab":    {"Lyrics", "Artist", "Album", "YouTube"},
	}
)

type EqualizerPreset struct {
	ID     *string     `json:"id"`
	Name   *string     `json:"name"`
	Preamp float64     `json:"preamp"`
	Gains  [10]float64 `json:"gains"`
}

// UserPreferences are every preference Koel knows, with the default where the user stored none or an invalid one.
// The Last.fm session key and the ListenBrainz token are as stored, encrypted.
type UserPreferences struct {
	Volume                      float64           `json:"volume"`
	RepeatMode                  string            `json:"repeat_mode"`
	CurrentEqualizerPreset      EqualizerPreset   `json:"current_equalizer_preset"`
	EqualizerPresets            []EqualizerPreset `json:"equalizer_presets"`
	AlbumsViewMode              string            `json:"albums_view_mode"`
	ArtistsViewMode             string            `json:"artists_view_mode"`
	RadioStationsViewMode       string            `json:"radio_stations_view_mode"`
	AlbumsSortField             string            `json:"albums_sort_field"`
	ArtistsSortField            string            `json:"artists_sort_field"`
	GenresSortField             string            `json:"genres_sort_field"`
	PodcastsSortField           string            `json:"podcasts_sort_field"`
	RadioStationsSortField      string            `json:"radio_stations_sort_field"`
	AlbumsSortOrder             string            `json:"albums_sort_order"`
	ArtistsSortOrder            string            `json:"artists_sort_order"`
	GenresSortOrder             string            `json:"genres_sort_order"`
	PodcastsSortOrder           string            `json:"podcasts_sort_order"`
	RadioStationsSortOrder      string            `json:"radio_stations_sort_order"`
	AlbumsFavoritesOnly         bool              `json:"albums_favorites_only"`
	ArtistsFavoritesOnly        bool              `json:"artists_favorites_only"`
	PodcastsFavoritesOnly       bool              `json:"podcasts_favorites_only"`
	RadioStationsFavoritesOnly  bool              `json:"radio_stations_favorites_only"`
	Theme                       any               `json:"theme"`
	ShowNowPlayingNotification  bool              `json:"show_now_playing_notification"`
	ConfirmBeforeClosing        bool              `json:"confirm_before_closing"`
	TranscodeOnMobile           bool              `json:"transcode_on_mobile"`
	TranscodeQuality            int64             `json:"transcode_quality"`
	StreamLosslessWhenSupported bool              `json:"stream_lossless_when_supported"`
	ShowAlbumArtOverlay         bool              `json:"show_album_art_overlay"`
	MakeUploadsPublic           bool              `json:"make_uploads_public"`
	DetectDuplicateUploads      bool              `json:"detect_duplicate_uploads"`
	IncludePublicMedia          bool              `json:"include_public_media"`
	SupportBarNoBugging         bool              `json:"support_bar_no_bugging"`
	ContinuousPlayback          bool              `json:"continuous_playback"`
	CrossfadeDuration           int64             `json:"crossfade_duration"`
	MusicPlaybackSpeed          float64           `json:"music_playback_speed"`
	PodcastPlaybackSpeed        float64           `json:"podcast_playback_speed"`
	NormalizeVolume             bool              `json:"normalize_volume"`
	ShowWaveform                bool              `json:"show_waveform"`
	ShowListenTogetherGlow      bool              `json:"show_listen_together_glow"`
	LyricsZoomLevel             int64             `json:"lyrics_zoom_level"`
	Visualizer                  any               `json:"visualizer"`
	ActiveExtraPanelTab         *string           `json:"active_extra_panel_tab"`
	LastFMSessionKey            *string           `json:"lastfm_session_key"`
	ListenBrainzToken           *string           `json:"listenbrainz_token"`
	HomeBlocksOrder             []string          `json:"home_blocks_order"`
}

// ParseUserPreferences reads what PHP Koel stores in users.preferences.
func ParseUserPreferences(stored map[string]jsontext.Value, defaultTranscodeQuality int) UserPreferences {
	preferences := decodePreferences(stored)

	return UserPreferences{
		Volume:                      preferences.float("volume", 7),
		RepeatMode:                  preferences.choice("repeat_mode"),
		CurrentEqualizerPreset:      preferences.currentEqualizerPreset(),
		EqualizerPresets:            preferences.savedEqualizerPresets(),
		AlbumsViewMode:              preferences.viewMode("albums_view_mode"),
		ArtistsViewMode:             preferences.viewMode("artists_view_mode"),
		RadioStationsViewMode:       preferences.viewMode("radio_stations_view_mode"),
		AlbumsSortField:             preferences.choice("albums_sort_field"),
		ArtistsSortField:            preferences.choice("artists_sort_field"),
		GenresSortField:             preferences.choice("genres_sort_field"),
		PodcastsSortField:           preferences.choice("podcasts_sort_field"),
		RadioStationsSortField:      preferences.choice("radio_stations_sort_field"),
		AlbumsSortOrder:             preferences.sortOrder("albums_sort_order"),
		ArtistsSortOrder:            preferences.sortOrder("artists_sort_order"),
		GenresSortOrder:             preferences.sortOrder("genres_sort_order"),
		PodcastsSortOrder:           preferences.sortOrder("podcasts_sort_order"),
		RadioStationsSortOrder:      preferences.sortOrder("radio_stations_sort_order"),
		AlbumsFavoritesOnly:         preferences.bool("albums_favorites_only", false),
		ArtistsFavoritesOnly:        preferences.bool("artists_favorites_only", false),
		PodcastsFavoritesOnly:       preferences.bool("podcasts_favorites_only", false),
		RadioStationsFavoritesOnly:  preferences.bool("radio_stations_favorites_only", false),
		Theme:                       preferences.raw("theme", "classic"),
		ShowNowPlayingNotification:  preferences.bool("show_now_playing_notification", true),
		ConfirmBeforeClosing:        preferences.bool("confirm_before_closing", false),
		TranscodeOnMobile:           preferences.bool("transcode_on_mobile", true),
		TranscodeQuality:            preferences.transcodeQuality(defaultTranscodeQuality),
		StreamLosslessWhenSupported: preferences.bool("stream_lossless_when_supported", true),
		ShowAlbumArtOverlay:         preferences.bool("show_album_art_overlay", true),
		MakeUploadsPublic:           preferences.bool("make_uploads_public", false),
		DetectDuplicateUploads:      preferences.bool("detect_duplicate_uploads", true),
		IncludePublicMedia:          preferences.bool("include_public_media", true),
		SupportBarNoBugging:         preferences.bool("support_bar_no_bugging", false),
		ContinuousPlayback:          preferences.bool("continuous_playback", false),
		CrossfadeDuration:           preferences.crossfadeDuration(),
		MusicPlaybackSpeed:          preferences.playbackSpeed("music_playback_speed"),
		PodcastPlaybackSpeed:        preferences.playbackSpeed("podcast_playback_speed"),
		NormalizeVolume:             preferences.bool("normalize_volume", true),
		ShowWaveform:                preferences.bool("show_waveform", true),
		ShowListenTogetherGlow:      preferences.bool("show_listen_together_glow", true),
		LyricsZoomLevel:             int64(preferences.float("lyrics_zoom_level", 1)),
		Visualizer:                  preferences.raw("visualizer", "default"),
		ActiveExtraPanelTab:         preferences.extraPanelTab(),
		LastFMSessionKey:            preferences.text("lastfm_session_key"),
		ListenBrainzToken:           preferences.text("listenbrainz_token"),
		HomeBlocksOrder:             preferences.homeBlocksOrder(),
	}
}

// storedPreferences leaves out the preferences stored as null, so their defaults apply.
type storedPreferences map[string]any

func decodePreferences(stored map[string]jsontext.Value) storedPreferences {
	preferences := make(storedPreferences, len(stored))
	for key, encoded := range stored {
		var value any
		if err := json.Unmarshal(encoded, &value); err == nil && value != nil {
			preferences[key] = value
		}
	}

	return preferences
}

func (preferences storedPreferences) raw(key string, fallback any) any {
	if value, ok := preferences[key]; ok {
		return value
	}

	return fallback
}

func (preferences storedPreferences) bool(key string, fallback bool) bool {
	return looseBool(preferences.raw(key, fallback))
}

func (preferences storedPreferences) float(key string, fallback float64) float64 {
	return looseFloat(preferences.raw(key, fallback))
}

func (preferences storedPreferences) text(key string) *string {
	text, ok := preferences[key].(string)
	if !ok {
		return nil
	}

	return &text
}

// choice is the stored value when it's one of the preference's choices, or else the first of them.
func (preferences storedPreferences) choice(key string) string {
	choices := preferenceChoices[key]
	if text, ok := preferences[key].(string); ok && slices.Contains(choices, text) {
		return text
	}

	return choices[0]
}

func (preferences storedPreferences) viewMode(key string) string {
	if mode := preferences.choice(key); mode == "table" || mode == "list" {
		return "table"
	}

	return "grid"
}

func (preferences storedPreferences) sortOrder(key string) string {
	if order, ok := preferences[key].(string); ok && strings.EqualFold(order, "desc") {
		return "desc"
	}

	return "asc"
}

func (preferences storedPreferences) playbackSpeed(key string) float64 {
	if speed := preferences.float(key, 1); slices.Contains(playbackSpeeds, speed) {
		return speed
	}

	return 1
}

func (preferences storedPreferences) crossfadeDuration() int64 {
	if duration := LooseInt(preferences["crossfade_duration"]); duration >= 0 && duration <= maxCrossfadeDuration {
		return duration
	}

	return 0
}

func (preferences storedPreferences) transcodeQuality(fallback int) int64 {
	stored, ok := preferences["transcode_quality"]
	if !ok {
		return int64(fallback)
	}

	if quality := LooseInt(stored); slices.Contains(transcodeQualities, quality) {
		return quality
	}

	return fallbackTranscodeQuality
}

func (preferences storedPreferences) extraPanelTab() *string {
	tab := preferences.text("active_extra_panel_tab")
	if tab == nil || !slices.Contains(preferenceChoices["active_extra_panel_tab"], *tab) {
		return nil
	}

	return tab
}

func (preferences storedPreferences) homeBlocksOrder() []string {
	blocks := []string{}
	stored, _ := preferences["home_blocks_order"].([]any)
	for _, block := range stored {
		if name, ok := block.(string); ok {
			blocks = append(blocks, name)
		}
	}

	return blocks
}

// currentEqualizerPreset also reads the key older versions stored the preset under.
func (preferences storedPreferences) currentEqualizerPreset() EqualizerPreset {
	stored, ok := preferences["current_equalizer_preset"]
	if !ok {
		stored = preferences["equalizer"]
	}

	if preset, ok := parseEqualizerPreset(stored); ok {
		return preset
	}

	return EqualizerPreset{Name: new("Default")}
}

func (preferences storedPreferences) savedEqualizerPresets() []EqualizerPreset {
	presets := []EqualizerPreset{}
	stored, _ := preferences["equalizer_presets"].([]any)
	for _, value := range stored {
		if preset, ok := parseEqualizerPreset(value); ok && preset.ID != nil && preset.Name != nil {
			presets = append(presets, preset)
		}
	}

	return presets
}

func parseEqualizerPreset(stored any) (EqualizerPreset, bool) {
	fields, _ := stored.(map[string]any)

	id, validID := optionalText(fields["id"])
	name, validName := optionalText(fields["name"])
	preamp, validPreamp := numeric(fields["preamp"])
	gains, _ := fields["gains"].([]any)

	preset := EqualizerPreset{ID: id, Name: name, Preamp: preamp}
	if !validID || !validName || !validPreamp || len(gains) != len(preset.Gains) {
		return EqualizerPreset{}, false
	}

	for i, gain := range gains {
		var ok bool
		if preset.Gains[i], ok = numeric(gain); !ok {
			return EqualizerPreset{}, false
		}
	}

	return preset, true
}

// optionalText is nil for null, and invalid for anything but text that says something.
func optionalText(value any) (*string, bool) {
	if value == nil {
		return nil, true
	}

	text, ok := value.(string)

	return &text, ok && strings.TrimSpace(text) != ""
}

func numeric(value any) (float64, bool) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return 0, false
	}

	return numberOf(encoded)
}
