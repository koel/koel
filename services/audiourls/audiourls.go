// Package audiourls signs short-lived links that play or download audio as a user, for players that can't send a
// token, and the links that embeds play through. Like PHP Koel, a user's links are signed without their origin, so
// they work behind any host or CDN.
package audiourls

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/urls"

	"app/enums"
	"app/models"
	"app/services"
	"app/support"
)

// EmbedStreamRoute plays a song in an embed, through a signed link.
const EmbedStreamRoute = "embeds.stream"

const (
	extraValidTime      = 30 * time.Minute
	embedStreamLifetime = 24 * time.Hour
)

func relativeSigner(ctx context.Context) *urls.Generator {
	return support.PathSigner(ctx, "time")
}

// SongPlayURL is valid for the song's length and half an hour more. A link to the transcode leaves the lossless
// formats out, as the transcode plays everywhere.
func SongPlayURL(
	ctx context.Context,
	song models.Song,
	user models.User,
	transcodes bool,
	losslessFormats []enums.LosslessFormat,
	origin string,
) (string, error) {
	parameters := url.Values{"user": {support.ValueOf(user.PublicID)}}
	path := "/play/" + song.ID

	if transcodes {
		path += "/1"
	} else {
		for index, format := range losslessFormats {
			parameters.Set(fmt.Sprintf("lossless[%d]", index), string(format))
		}
	}

	playback := time.Duration(math.Ceil(song.Length)) * time.Second

	link, err := SignRelative(ctx, path, parameters, playback)
	if err != nil {
		return "", err
	}

	return services.From(ctx).Koel.StaticURL(origin, link), nil
}

func SongDownloadURL(ctx context.Context, song models.Song, user models.User, origin string) (string, error) {
	parameters := url.Values{"songs[0]": {song.ID}, "user": {support.ValueOf(user.PublicID)}}

	link, err := SignRelative(ctx, "/download/songs", parameters, 0)
	if err != nil {
		return "", err
	}

	return strings.TrimRight(origin, "/") + link, nil
}

func RadioStreamURL(ctx context.Context, station models.RadioStation, user models.User, origin string) (string, error) {
	link, err := SignRelative(ctx, "/radio/stream/"+station.ID, url.Values{"user": {support.ValueOf(user.PublicID)}}, 0)
	if err != nil {
		return "", err
	}

	return services.From(ctx).Koel.StaticURL(origin, link), nil
}

// EmbedSongURL signs the link that an embed plays the song through.
func EmbedSongURL(ctx context.Context, song models.Song, embedID, encryptedOptions string) (string, error) {
	link, err := urls.TemporarySignedRoute(ctx, EmbedStreamRoute, embedStreamLifetime,
		"embed", embedID, "song", song.ID, "options", encryptedOptions)

	return services.From(ctx).Koel.SecureURL(link), err
}

// SignRelative signs the link for the playback time and half an hour more.
func SignRelative(ctx context.Context, path string, parameters url.Values, playback time.Duration) (string, error) {
	return relativeSigner(ctx).TemporarySignedURLUntil(path, date.Now(ctx).Add(playback+extraValidTime), parameters)
}

func HasValidRelativeSignature(ctx context.Context, link *url.URL) bool {
	return relativeSigner(ctx).Verify(link) == nil
}
