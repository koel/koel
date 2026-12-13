// Package listenbrainz sends what users play to their ListenBrainz accounts.
package listenbrainz

import (
	"context"
	"math"

	laravel "go.laravel.com"
	"go.laravel.com/crypt"
	"go.laravel.com/httpclient"

	"app/models"
	"app/services"
)

const clientName = "Koel"

type submission struct {
	ListenType string   `json:"listen_type"`
	Payload    []listen `json:"payload"`
}

type listen struct {
	ListenedAt int64 `json:"listened_at,omitzero"`
	Track      track `json:"track_metadata"`
}

type track struct {
	Artist         string         `json:"artist_name"`
	Title          string         `json:"track_name"`
	Album          string         `json:"release_name,omitzero"`
	AdditionalInfo additionalInfo `json:"additional_info"`
}

type additionalInfo struct {
	Duration         int64    `json:"duration_ms,omitzero"`
	TrackNumber      int64    `json:"tracknumber,omitzero"`
	RecordingMBID    string   `json:"recording_mbid,omitzero"`
	ReleaseMBID      string   `json:"release_mbid,omitzero"`
	ArtistMBIDs      []string `json:"artist_mbids,omitzero"`
	MediaPlayer      string   `json:"media_player"`
	SubmissionClient string   `json:"submission_client"`
}

// Token is empty until the user connects their account.
func Token(ctx context.Context, user models.User) string {
	stored := user.Preferences(services.From(ctx).Koel.DefaultTranscodeQuality()).ListenBrainzToken
	if stored == nil {
		return ""
	}

	token, err := crypt.DecryptString(ctx, *stored)
	if err != nil {
		return ""
	}

	return token
}

// Scrobble needs the song's artist and album loaded. A failure is only reported.
func Scrobble(ctx context.Context, song models.Song, token string, timestamp int64) {
	submit(ctx, token, submission{ListenType: "single", Payload: []listen{{ListenedAt: timestamp, Track: trackOf(song)}}})
}

// UpdateNowPlaying needs the song's artist and album loaded.
func UpdateNowPlaying(ctx context.Context, song models.Song, token string) {
	submit(ctx, token, submission{ListenType: "playing_now", Payload: []listen{{Track: trackOf(song)}}})
}

func submit(ctx context.Context, token string, submitted submission) {
	_, err := authorized(token).JSON(submitted).EnsureSuccessful().Post(ctx, endpointOf(ctx, "/1/submit-listens"))
	if err != nil {
		laravel.Report(ctx, err)
	}
}

func trackOf(song models.Song) track {
	metadata := track{
		Artist: song.Artist.Name(),
		Title:  song.Title(),
		AdditionalInfo: additionalInfo{
			Duration:         int64(math.Round(song.Length * 1000)),
			TrackNumber:      valueOf(song.Track),
			RecordingMBID:    valueOf(song.MBID),
			MediaPlayer:      clientName,
			SubmissionClient: clientName,
		},
	}

	if mbid := valueOf(song.Artist.MBID); mbid != "" {
		metadata.AdditionalInfo.ArtistMBIDs = []string{mbid}
	}

	if song.Album != nil {
		metadata.AdditionalInfo.ReleaseMBID = valueOf(song.Album.MBID)
		if song.Album.IsStandard() {
			metadata.Album = song.Album.Name()
		}
	}

	return metadata
}

func valueOf[T any](value *T) T {
	if value == nil {
		return *new(T)
	}

	return *value
}

// IsValidToken takes a token it can't ask ListenBrainz about for an invalid one.
func IsValidToken(ctx context.Context, token string) bool {
	response, err := authorized(token).Get(ctx, endpointOf(ctx, "/1/validate-token"))
	if err != nil {
		return false
	}

	answer, err := response.JSON[struct {
		Valid bool `json:"valid"`
	}]()

	return err == nil && answer.Valid
}

func authorized(token string) *httpclient.Client {
	return httpclient.AcceptJSON().Header("Authorization", "Token "+token)
}

func endpointOf(ctx context.Context, path string) string {
	return services.From(ctx).Koel.ListenBrainzEndpoint + path
}
