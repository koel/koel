package resources

import "app/repositories"

type QueueStateResource struct {
	Type             string         `json:"type"`
	Songs            []SongResource `json:"songs"`
	CurrentSong      *SongResource  `json:"current_song"`
	PlaybackPosition int64          `json:"playback_position"`
}

func QueueState(state repositories.QueueState, view View) QueueStateResource {
	resource := QueueStateResource{
		Type:             "queue-states",
		Songs:            Songs(state.Songs, view),
		PlaybackPosition: state.PlaybackPosition,
	}
	if state.CurrentSong != nil {
		resource.CurrentSong = new(Song(*state.CurrentSong, view))
	}

	return resource
}
