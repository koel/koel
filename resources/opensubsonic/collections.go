package opensubsonic

import (
	"net/mail"
	"strings"
	"time"

	"app/models"
	"app/repositories"
)

type Playlist struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Comment   string  `json:"comment"`
	Owner     string  `json:"owner"`
	IsPublic  bool    `json:"public"`
	SongCount int64   `json:"songCount"`
	Duration  int64   `json:"duration"`
	Created   *string `json:"created,omitzero"`
	Changed   *string `json:"changed,omitzero"`
	CoverArt  string  `json:"coverArt,omitzero"`
}

func PlaylistOf(playlist models.Playlist, totals repositories.PlaylistTotals) Playlist {
	owner, _ := playlist.Owner()

	return Playlist{
		ID:        playlist.ID,
		Name:      playlist.Name,
		Comment:   playlist.Description,
		Owner:     owner.Email,
		SongCount: totals.SongCount,
		Duration:  roundSeconds(totals.Length),
		Created:   formatDate(playlist.CreatedAt),
		Changed:   formatDate(playlist.UpdatedAt),
		CoverArt:  idWithCover(playlist.ID, playlist.Cover),
	}
}

type PlaylistWithSongs struct {
	Playlist
	Songs []Song `json:"entry"`
}

func PlaylistWithSongsOf(playlist models.Playlist, songs []models.Song) PlaylistWithSongs {
	totals := repositories.PlaylistTotals{SongCount: int64(len(songs))}
	for _, song := range songs {
		totals.Length += song.Length
	}

	return PlaylistWithSongs{Playlist: PlaylistOf(playlist, totals), Songs: MapTo(songs, SongOf)}
}

type PlayQueue struct {
	Username  string `json:"username"`
	Changed   string `json:"changed"`
	ChangedBy string `json:"changedBy"`
	Current   string `json:"current,omitzero"`
	Position  int64  `json:"position"`
	Songs     []Song `json:"entry,omitempty"`
}

// PlayQueueOf starts at the first song when the user hasn't played any of them yet.
func PlayQueueOf(user models.User, state repositories.QueueState) PlayQueue {
	queue := PlayQueue{
		Username:  user.Email,
		ChangedBy: "koel",
		Position:  state.PlaybackPosition * 1000,
		Songs:     MapTo(state.Songs, SongOf),
	}

	if changed := formatDate(state.ChangedAt); changed != nil {
		queue.Changed = *changed
	}

	if state.ChangedBy != nil && *state.ChangedBy != "" {
		queue.ChangedBy = *state.ChangedBy
	}

	if state.CurrentSong != nil {
		queue.Current = state.CurrentSong.ID
	} else if len(state.Songs) > 0 {
		queue.Current = state.Songs[0].ID
	}

	return queue
}

type PodcastChannel struct {
	ID               string           `json:"id"`
	URL              string           `json:"url"`
	Title            string           `json:"title"`
	Description      string           `json:"description,omitzero"`
	CoverArt         string           `json:"coverArt"`
	OriginalImageURL string           `json:"originalImageUrl,omitzero"`
	Status           string           `json:"status"`
	Episodes         []PodcastEpisode `json:"episode,omitzero"`
}

// PodcastChannelOf leaves the episodes to the caller, since not every client asks for them.
func PodcastChannelOf(podcast models.Podcast) PodcastChannel {
	return PodcastChannel{
		ID:               podcast.ID,
		URL:              podcast.URL,
		Title:            podcast.Title,
		Description:      podcast.Description,
		CoverArt:         podcast.ID,
		OriginalImageURL: podcast.Image,
		Status:           "completed",
	}
}

type PodcastEpisode struct {
	ID          string  `json:"id"`
	StreamID    string  `json:"streamId"`
	ChannelID   *string `json:"channelId"`
	Parent      *string `json:"parent"`
	IsDir       bool    `json:"isDir"`
	Title       string  `json:"title"`
	Description *string `json:"description,omitzero"`
	CoverArt    *string `json:"coverArt"`
	Size        *int64  `json:"size,omitzero"`
	ContentType *string `json:"contentType,omitzero"`
	Suffix      string  `json:"suffix,omitzero"`
	Duration    int64   `json:"duration"`
	Created     *string `json:"created,omitzero"`
	PublishDate *string `json:"publishDate,omitzero"`
	Status      string  `json:"status"`
	Type        string  `json:"type"`
	IsVideo     bool    `json:"isVideo"`
}

func PodcastEpisodeOf(episode models.Song) PodcastEpisode {
	metadata := episode.Metadata()
	path, _, _ := strings.Cut(episode.Path, "?")

	return PodcastEpisode{
		ID:          episode.ID,
		StreamID:    episode.ID,
		ChannelID:   episode.PodcastID,
		Parent:      episode.PodcastID,
		Title:       episode.Title(),
		Description: metadata.Description,
		CoverArt:    episode.PodcastID,
		Size:        episode.FileSize,
		ContentType: episode.MimeType,
		Suffix:      suffixOf(path),
		Duration:    roundSeconds(episode.Length),
		Created:     formatDate(episode.CreatedAt),
		PublishDate: publishDateOf(metadata.PubDate, episode.CreatedAt),
		Status:      "completed",
		Type:        "podcast",
	}
}

// publishDateOf keeps the feed's own time zone.
func publishDateOf(stated *string, created *time.Time) *string {
	if stated != nil {
		if date, err := mail.ParseDate(*stated); err == nil {
			return new(date.Format("2006-01-02T15:04:05-07:00"))
		}
	}

	return formatDate(created)
}

type InternetRadioStation struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	StreamURL   string  `json:"streamUrl"`
	HomepageURL *string `json:"homePageUrl,omitzero"`
}

func InternetRadioStationOf(station models.RadioStation) InternetRadioStation {
	return InternetRadioStation{ID: station.ID, Name: station.Name, StreamURL: station.URL, HomepageURL: station.HomepageURL}
}
