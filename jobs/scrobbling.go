package jobs

import (
	"context"
	"slices"

	"go.laravel.com/model"

	"app/models"
	"app/repositories"
	"app/services/lastfm"
	"app/services/scrobbling"
)

type Scrobble struct {
	User      models.User `queue:"model"`
	Song      models.Song `queue:"model"`
	Timestamp int64
}

func (job Scrobble) Handle(ctx context.Context) error {
	if err := model.LoadMissing(ctx, &job.Song, "artist", "album"); err != nil {
		return err
	}
	scrobbling.Scrobble(ctx, job.User, job.Song, job.Timestamp)

	return nil
}

type UpdateNowPlaying struct {
	User models.User `queue:"model"`
	Song models.Song `queue:"model"`
}

func (job UpdateNowPlaying) Handle(ctx context.Context) error {
	if err := model.LoadMissing(ctx, &job.Song, "artist", "album"); err != nil {
		return err
	}

	if job.Song.IsScrobbleable() {
		scrobbling.UpdateNowPlaying(ctx, job.User, job.Song)
	}

	return nil
}

// SyncLovesToLastFM loves the songs the user marked as favorites, or takes the love back.
type SyncLovesToLastFM struct {
	User         models.User `queue:"model"`
	SongIDs      []string
	AreFavorites bool
}

func (job SyncLovesToLastFM) Handle(ctx context.Context) error {
	sessionKey := lastfm.SessionKey(ctx, job.User)
	if sessionKey == "" {
		return nil
	}

	songs, err := repositories.GetSongsByIDs(ctx, job.SongIDs)
	if err != nil {
		return err
	}

	if err := model.LoadMany(ctx, songs, "artist"); err != nil {
		return err
	}

	songs = slices.DeleteFunc(songs, func(song models.Song) bool { return !song.IsScrobbleable() })
	lastfm.ChangeLoves(ctx, songs, sessionKey, job.AreFavorites)

	return nil
}
