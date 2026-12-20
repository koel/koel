package resources

import (
	"context"

	"app/models"
	"app/repositories"
	"app/services/listeningsessions"
)

type ListeningSessionResource struct {
	Type           string                           `json:"type"`
	Token          string                           `json:"token"`
	Code           string                           `json:"code"`
	CurrentSongID  *string                          `json:"current_song_id"`
	AnchorPosition float64                          `json:"anchor_position"`
	AnchoredAt     int64                            `json:"anchored_at"`
	IsPlaying      bool                             `json:"is_playing"`
	Version        int64                            `json:"version"`
	ServerTime     int64                            `json:"server_time"`
	Songs          []ListeningSessionSongResource   `json:"songs"`
	Members        []ListeningSessionMemberResource `json:"members"`
}

// ListeningSessionSongResource marks the songs the member may play only because the session queues them.
type ListeningSessionSongResource struct {
	SongResource
	OnlyThroughSession bool `json:"only_through_session"`
}

type ListeningSessionMemberResource struct {
	ID          *string `json:"id"`
	Name        string  `json:"name"`
	Avatar      string  `json:"avatar"`
	IsHost      bool    `json:"is_host"`
	IsConnected bool    `json:"is_connected"`
}

// ListeningSessionVersionResource tells a member's browser which reads of the session came before its change.
type ListeningSessionVersionResource struct {
	Version int64 `json:"version"`
}

// ListeningSession needs the session's members. Browsers work out how far their clock is off from the server time,
// which is when the request arrived.
func ListeningSession(
	ctx context.Context,
	session models.ListeningSession,
	serverTime int64,
	view View,
) (ListeningSessionResource, error) {
	songs, err := repositories.GetSongsInListeningSession(ctx, view.Viewer, session)
	if err != nil {
		return ListeningSessionResource{}, err
	}

	open, err := repositories.FilterSongIDsOpenToUser(ctx, view.Viewer, mapTo(songs, func(song models.Song) string { return song.ID }))
	if err != nil {
		return ListeningSessionResource{}, err
	}

	connected, err := listeningsessions.FindConnectedMembers(ctx, session)
	if err != nil {
		return ListeningSessionResource{}, err
	}

	isOpen := make(map[string]bool, len(open))
	for _, id := range open {
		isOpen[id] = true
	}

	return ListeningSessionResource{
		Type:           "listening-sessions",
		Token:          session.Token,
		Code:           session.Code,
		CurrentSongID:  session.CurrentSongID,
		AnchorPosition: session.AnchorPosition,
		AnchoredAt:     session.AnchoredAtMs,
		IsPlaying:      session.IsPlaying,
		Version:        session.Version,
		ServerTime:     serverTime,
		Songs: mapTo(songs, func(song models.Song) ListeningSessionSongResource {
			return ListeningSessionSongResource{SongResource: Song(song, view), OnlyThroughSession: !isOpen[song.ID]}
		}),
		Members: mapTo(session.Members, func(member models.User) ListeningSessionMemberResource {
			return ListeningSessionMemberResource{
				ID:          member.PublicID,
				Name:        member.Name,
				Avatar:      view.avatarURL(member),
				IsHost:      member.ID == session.HostID,
				IsConnected: connected[member.ID],
			}
		}),
	}, nil
}
