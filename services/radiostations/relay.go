package radiostations

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/date"

	"app/models"
	"app/services"
	"app/services/icy"
)

const (
	silenceTimeout     = 10 * time.Second
	nowPlayingLifetime = 10 * time.Minute
)

// NowPlaying is what a station last said it was playing.
type NowPlaying struct {
	StreamTitle *string `json:"stream_title"`
	UpdatedAt   *string `json:"updated_at"`
}

func GetNowPlaying(ctx context.Context, station models.RadioStation) (NowPlaying, error) {
	nowPlaying, _, err := cache.Get[NowPlaying](ctx, nowPlayingKey(station))

	return nowPlaying, err
}

// Relay writes the station's audio until the station or ctx ends, and remembers the titles the station mixes into it.
// A station that can't be reached gives nothing.
func Relay(ctx context.Context, station models.RadioStation, destination io.Writer) error {
	response := connect(ctx, station.URL)
	if response == nil {
		return nil
	}
	defer response.Body.Close()

	var audio io.Reader = response.Body
	interval, err := strconv.Atoi(strings.TrimSpace(response.Header.Get("Icy-Metaint")))
	if err == nil && interval > 0 {
		audio = icy.NewReader(audio, interval, func(title string) { rememberNowPlaying(ctx, station, title) })
	}

	_, err = io.Copy(destination, audio)
	if ctx.Err() != nil {
		return nil
	}

	return err
}

// connect asks for titles first, then tries without, as some stations refuse to send them.
func connect(ctx context.Context, url string) *http.Response {
	client := services.From(ctx).SafeHTTP.Timeout(silenceTimeout).EnsureSuccessful()

	if response, err := client.Header("Icy-MetaData", "1").Stream(ctx, http.MethodGet, url); err == nil {
		return response
	}

	response, err := client.Stream(ctx, http.MethodGet, url)
	if err != nil {
		return nil
	}

	return response
}

func rememberNowPlaying(ctx context.Context, station models.RadioStation, title string) {
	nowPlaying := NowPlaying{
		StreamTitle: &title,
		UpdatedAt:   new(date.Now(ctx).UTC().Format("2006-01-02T15:04:05.000000Z")),
	}

	if err := cache.Put(ctx, nowPlayingKey(station), nowPlaying, nowPlayingLifetime); err != nil {
		laravel.Report(ctx, err)
	}
}

func nowPlayingKey(station models.RadioStation) string {
	return "radio.metadata." + station.ID
}
