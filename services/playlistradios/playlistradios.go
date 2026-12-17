// Package playlistradios broadcasts a playlist, a user's favorites, a genre, an artist, or a user's whole library, as a
// radio station, which anyone with its secret link may tune in to.
package playlistradios

import (
	"context"
	"iter"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/urls"

	"app/models"
	"app/services"
	"app/services/onair"
)

// StreamRoute is the name of the route a station plays at, and StreamFile what its address ends with.
const (
	StreamRoute = "playlist-radio.stream"
	StreamFile  = "stream.mp3"
)

// Start keeps the link of a station that is on already.
func Start(ctx context.Context, source models.RadioSource) (models.PlaylistRadio, error) {
	radio, _, err := model.FirstOrCreate[models.PlaylistRadio](ctx, db.Values(source), db.Values{
		"token":      str.UUID(),
		"started_at": date.Now(ctx),
	})

	return radio, err
}

// Stop ends the station's streams, and its link stops working.
func Stop(ctx context.Context, radio *models.PlaylistRadio) error {
	if err := model.Delete(ctx, radio); err != nil {
		return err
	}

	services.From(ctx).RadioBroadcasts.Stop(radio.Token)

	return nil
}

func StreamURL(ctx context.Context, radio models.PlaylistRadio) (string, error) {
	link, err := urls.Route(ctx, StreamRoute, "token", radio.Token, "file", StreamFile)

	return services.From(ctx).Koel.SecureURL(link), err
}

// TuneIn listens to the station until it or ctx ends.
func TuneIn(ctx context.Context, radio models.PlaylistRadio) iter.Seq[onair.Segment] {
	bitRate := mp3BitRate(services.From(ctx).Streaming.BitRate())

	return services.From(ctx).RadioBroadcasts.TuneIn(ctx, radio.Token, onair.Program{
		BacklogSize: burstSeconds * bytesPerSecond(bitRate),
		Play: func(ctx context.Context, send func(onair.Segment)) {
			player := &player{token: radio.Token, bitRate: bitRate, send: send, pacer: newPacer(bitRate)}
			if err := player.run(ctx); err != nil && ctx.Err() == nil {
				laravel.Report(ctx, err)
			}
		},
	})
}
