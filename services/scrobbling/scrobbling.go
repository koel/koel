// Package scrobbling sends plays to whichever of Last.fm and ListenBrainz the user connected.
package scrobbling

import (
	"context"

	"app/models"
	"app/services/lastfm"
	"app/services/listenbrainz"
)

func IsConnected(ctx context.Context, user models.User) bool {
	return lastfm.SessionKey(ctx, user) != "" || listenbrainz.Token(ctx, user) != ""
}

// Scrobble needs the song's artist and album loaded.
func Scrobble(ctx context.Context, user models.User, song models.Song, timestamp int64) {
	if sessionKey := lastfm.SessionKey(ctx, user); sessionKey != "" {
		lastfm.Scrobble(ctx, song, sessionKey, timestamp)
	}

	if token := listenbrainz.Token(ctx, user); token != "" {
		listenbrainz.Scrobble(ctx, song, token, timestamp)
	}
}

// UpdateNowPlaying needs the song's artist and album loaded.
func UpdateNowPlaying(ctx context.Context, user models.User, song models.Song) {
	if sessionKey := lastfm.SessionKey(ctx, user); sessionKey != "" {
		lastfm.UpdateNowPlaying(ctx, song, sessionKey)
	}

	if token := listenbrainz.Token(ctx, user); token != "" {
		listenbrainz.UpdateNowPlaying(ctx, song, token)
	}
}
