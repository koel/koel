package resources

import (
	"app/enums"
	"app/models"
	"app/services/assistant"
	"app/services/assistant/actions"
	"app/services/settings"
)

// AISettingsResource says whether there is an API key, never which one.
type AISettingsResource struct {
	Enabled   bool              `json:"enabled"`
	Provider  *enums.AIProvider `json:"provider"`
	HasAPIKey bool              `json:"has_api_key"`
}

func AISettings(ai settings.AI) AISettingsResource {
	resource := AISettingsResource{Enabled: ai.Enabled, HasAPIKey: ai.APIKey != ""}
	if ai.Provider != "" {
		resource.Provider = &ai.Provider
	}

	return resource
}

type AssistantReplyResource struct {
	Message        string  `json:"message"`
	Action         *string `json:"action"`
	Data           any     `json:"data"`
	ConversationID string  `json:"conversation_id"`
}

type AssistantFailureResource struct {
	Message string  `json:"message"`
	Action  *string `json:"action"`
	Data    []any   `json:"data"`
}

func AssistantFailure(message string) AssistantFailureResource {
	return AssistantFailureResource{Message: message, Data: []any{}}
}

func AssistantReply(reply assistant.Reply, view View) (AssistantReplyResource, error) {
	resource := AssistantReplyResource{Message: reply.Message, Data: []any{}, ConversationID: reply.ConversationID}
	if reply.Action == nil {
		return resource, nil
	}

	resource.Action = new(reply.Action.Name())
	data, err := assistantActionData(reply.Action, view)
	resource.Data = data

	return resource, err
}

func assistantActionData(action actions.Action, view View) (map[string]any, error) {
	switch action := action.(type) {
	case actions.PlaySongs:
		return map[string]any{"songs": Songs(action.Songs, view), "queue": action.Queue}, nil
	case actions.SuggestSongs:
		return map[string]any{"songs": Songs(action.Songs, view), "list": action.List}, nil
	case actions.PlayEpisode:
		return map[string]any{"episode": Song(action.Episode, view), "position": action.Position}, nil
	case actions.PlayRadioStation:
		station, err := RadioStation(action.Station, view)

		return map[string]any{"station": station}, err
	case actions.AddRadioStation:
		station, err := RadioStation(action.Station, view)

		return map[string]any{"station": station}, err
	case actions.AddPodcast:
		return map[string]any{"podcast": Podcast(action.Subscription)}, nil
	case actions.AddToFavorites:
		return favoriteablesData(action.Items, view)
	case actions.RemoveFromFavorites:
		return favoriteablesData(action.Items, view)
	case actions.AddToPlaylist:
		return playlistSongsData(action.Songs, action.Playlist, view), nil
	case actions.RemoveFromPlaylist:
		return playlistSongsData(action.Songs, action.Playlist, view), nil
	case actions.CreateSmartPlaylist:
		return map[string]any{"playlist": Playlist(action.Playlist, view)}, nil
	case actions.UpdateAlbum:
		album, err := Album(action.Album, view)

		return map[string]any{"album": album}, err
	case actions.UpdateArtist:
		artist, err := Artist(action.Artist, view)

		return map[string]any{"artist": artist}, err
	case actions.ShowLyrics:
		return map[string]any{"lyrics": action.Lyrics}, nil
	case actions.UpdateLyrics:
		return map[string]any{"lyrics": action.Song.Lyrics(), "song": Song(action.Song, view)}, nil
	}

	return nil, nil
}

func playlistSongsData(songs []models.Song, playlist models.Playlist, view View) map[string]any {
	return map[string]any{"songs": Songs(songs, view), "playlist": Playlist(playlist, view)}
}

func favoriteablesData(items actions.Favoriteables, view View) (map[string]any, error) {
	data := map[string]any{"type": items.Type}
	var err error

	switch items.Type {
	case enums.FavoritePlayable:
		data["songs"] = Songs(items.Songs, view)
	case enums.FavoriteAlbum:
		data["albums"], err = Albums(items.Albums, view)
	case enums.FavoriteArtist:
		data["artists"], err = Artists(items.Artists, view)
	case enums.FavoritePodcast:
		data["podcasts"] = Podcasts(items.Podcasts)
	case enums.FavoriteRadioStation:
		data["stations"], err = RadioStations(items.Stations, view)
	}

	return data, err
}
