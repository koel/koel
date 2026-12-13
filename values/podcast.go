package values

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"math"
)

// EpisodeMetadata is stored with each episode.
type EpisodeMetadata struct {
	Link        *string      `json:"link"`
	PubDate     *string      `json:"pub_date"`
	Description *string      `json:"description"`
	Duration    *int64       `json:"duration"`
	Image       *string      `json:"image"`
	Explicit    *bool        `json:"explicit"`
	Transcripts []Transcript `json:"transcripts"`
	Episode     *int64       `json:"episode"`
	Season      *int64       `json:"season"`
	Type        *string      `json:"type"`
	Block       *bool        `json:"block"`
}

// PodcastMetadata is stored with each podcast.
type PodcastMetadata struct {
	Locked    bool      `json:"locked"`
	GUID      *string   `json:"guid"`
	Author    *string   `json:"author"`
	Copyright *string   `json:"copyright"`
	Txts      []Txt     `json:"txts"`
	Fundings  []Funding `json:"fundings"`
	Type      *string   `json:"type"`
	Complete  bool      `json:"complete"`
}

type Transcript struct {
	URL      string  `json:"url"`
	Type     string  `json:"type"`
	Language *string `json:"language"`
	Rel      *string `json:"rel"`
}

type Txt struct {
	Content string  `json:"content"`
	Purpose *string `json:"purpose"`
}

type Funding struct {
	URL  string `json:"url"`
	Text string `json:"text"`
}

type PodcastCategory struct {
	Text        string           `json:"text"`
	SubCategory *PodcastCategory `json:"sub_category"`
}

// PodcastSubscriptionState is a subscriber's place in a podcast.
type PodcastSubscriptionState struct {
	CurrentEpisode *string            `json:"current_episode"`
	Progresses     map[string]float64 `json:"progresses"`
}

func (state *PodcastSubscriptionState) UnmarshalJSON(data []byte) error {
	var stored struct {
		CurrentEpisode *string        `json:"current_episode"`
		Progresses     jsontext.Value `json:"progresses"`
	}
	if err := json.Unmarshal(data, &stored); err != nil {
		return err
	}

	progresses := map[string]float64{}
	if stored.Progresses.Kind() == '{' {
		if err := json.Unmarshal(stored.Progresses, &progresses); err != nil {
			progresses = map[string]float64{}
		}
	}

	*state = PodcastSubscriptionState{CurrentEpisode: stored.CurrentEpisode, Progresses: progresses}

	return nil
}

// MarshalJSON writes no progress as an empty list and a whole-second position as an integer, as PHP does.
func (state PodcastSubscriptionState) MarshalJSON() ([]byte, error) {
	var progresses any = []any{}
	if len(state.Progresses) > 0 {
		positions := make(map[string]any, len(state.Progresses))
		for episodeID, position := range maps.All(state.Progresses) {
			if position == math.Trunc(position) {
				positions[episodeID] = int64(position)
			} else {
				positions[episodeID] = position
			}
		}
		progresses = positions
	}

	return json.Marshal(map[string]any{"current_episode": state.CurrentEpisode, "progresses": progresses}, json.Deterministic(true))
}
