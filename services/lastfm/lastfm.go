// Package lastfm sends what users play and love to their Last.fm accounts.
package lastfm

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/crypt"
	"go.laravel.com/httpclient"
	"go.laravel.com/str"
	"go.laravel.com/task"
	"go.laravel.com/urls"

	"app/models"
	"app/repositories"
	"app/services"
	"app/support"
)

const (
	endpoint         = "https://ws.audioscrobbler.com/2.0/"
	authorizationURL = "https://www.last.fm/api/auth/"

	// CallbackRoute is where Last.fm sends users back to.
	CallbackRoute = "lastfm.callback"

	connectStateLength   = 40
	connectStateLifetime = 10 * time.Minute
	lovesAtATime         = 5
)

// SessionKey is empty until Koel has Last.fm's credentials and the user connects their account.
func SessionKey(ctx context.Context, user models.User) string {
	settings := services.From(ctx)
	stored := user.Preferences(settings.Streaming.BitRate()).LastFMSessionKey
	if !settings.Koel.HasLastFMCredentials() || stored == nil {
		return ""
	}

	sessionKey, err := crypt.DecryptString(ctx, *stored)
	if err != nil {
		return ""
	}

	return sessionKey
}

// Scrobble needs the song's artist and album loaded. Like everything sent to Last.fm, a failure is only reported.
func Scrobble(ctx context.Context, song models.Song, sessionKey string, timestamp int64) {
	params := trackParams("track.scrobble", song, sessionKey)
	params.Set("timestamp", strconv.FormatInt(timestamp, 10))

	if err := send(ctx, params); err != nil {
		laravel.Report(ctx, err)
	}
}

// UpdateNowPlaying needs the song's artist and album loaded.
func UpdateNowPlaying(ctx context.Context, song models.Song, sessionKey string) {
	params := trackParams("track.updateNowPlaying", song, sessionKey)
	params.Set("duration", strconv.FormatFloat(song.Length, 'f', -1, 64))

	if err := send(ctx, params); err != nil {
		laravel.Report(ctx, err)
	}
}

func trackParams(method string, song models.Song, sessionKey string) url.Values {
	params := url.Values{"method": {method}, "artist": {song.Artist.Name()}, "track": {song.Title()}, "sk": {sessionKey}}
	if song.Album != nil && song.Album.IsStandard() {
		params.Set("album", song.Album.Name())
	}

	return params
}

// ChangeLoves loves the songs, or takes the user's love back. It reports several failures as one. The songs need
// their artists loaded.
func ChangeLoves(ctx context.Context, songs []models.Song, sessionKey string, areLoved bool) {
	method := "track.unlove"
	if areLoved {
		method = "track.love"
	}

	failures, err := task.Map(ctx, songs, lovesAtATime, func(ctx context.Context, song models.Song) (error, error) {
		return send(ctx, url.Values{
			"method": {method}, "artist": {song.Artist.Name()}, "track": {song.Title()}, "sk": {sessionKey},
		}), nil
	})

	failures = slices.DeleteFunc(append(failures, err), func(err error) bool { return err == nil })
	if len(failures) > 0 {
		laravel.Report(ctx, fmt.Errorf("sending %s to Last.fm failed for %d of %d songs: %w", method, len(failures), len(songs), failures[0]))
	}
}

func send(ctx context.Context, params url.Values) error {
	_, err := httpclient.Form(signed(ctx, params)).AcceptJSON().EnsureSuccessful().Post(ctx, endpoint)

	return err
}

// signed adds the API key, and the signature Last.fm wants: the parameters by name, then the secret.
func signed(ctx context.Context, params url.Values) url.Values {
	koel := services.From(ctx).Koel
	params.Set("api_key", koel.LastFMAPIKey)

	var payload strings.Builder
	for _, name := range slices.Sorted(maps.Keys(params)) {
		payload.WriteString(name + params.Get(name))
	}
	payload.WriteString(koel.LastFMAPISecret)

	signature := md5.Sum([]byte(payload.String()))
	params.Set("api_sig", hex.EncodeToString(signature[:]))

	return params
}

// ConnectURL is where the user lets Koel use their Last.fm account. Last.fm sends them back with a state that works
// once and says who they are.
func ConnectURL(ctx context.Context, user models.User) (string, error) {
	state := str.Random(connectStateLength)
	if err := cache.Put(ctx, connectStateKey(state), user.ID, connectStateLifetime); err != nil {
		return "", err
	}

	callback, err := urls.Route(ctx, CallbackRoute, "state", state)
	if err != nil {
		return "", err
	}

	query := url.Values{"api_key": {services.From(ctx).Koel.LastFMAPIKey}, "cb": {services.From(ctx).Koel.SecureURL(callback)}}

	return authorizationURL + "?" + query.Encode(), nil
}

// PullUserOfConnectState is nil when the state is unknown, used or expired.
func PullUserOfConnectState(ctx context.Context, state string) (*models.User, error) {
	userID, found, err := cache.Pull[int64](ctx, connectStateKey(state))
	if !found || err != nil {
		return nil, err
	}

	return repositories.FindUser(ctx, userID)
}

func connectStateKey(state string) string {
	return support.CacheKey("lastfm connect state", state)
}

// ErrInvalidToken says Last.fm gave no session key for the token.
var ErrInvalidToken = errors.New("the token was refused by Last.fm")

// SessionKeyFromToken trades the token Last.fm sent the user back with for a lasting key.
func SessionKeyFromToken(ctx context.Context, token string) (string, error) {
	params := signed(ctx, url.Values{"method": {"auth.getSession"}, "token": {token}})
	params.Set("format", "json")

	response, err := httpclient.Query(params).AcceptJSON().RedactURL().Get(ctx, endpoint)
	if err != nil {
		return "", err
	}

	granted, err := response.JSON[struct {
		Session struct {
			Key string `json:"key"`
		} `json:"session"`
	}]()
	if err != nil || granted.Session.Key == "" {
		return "", ErrInvalidToken
	}

	return granted.Session.Key, nil
}
