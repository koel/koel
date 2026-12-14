package jobs

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/services/encyclopedia"
	"app/services/musicbrainz"
)

const turnsWait = 30 * time.Second

// lookUpOptions let a lookup that MusicBrainz is still too busy for go back to the queue, again and again.
var lookUpOptions = queue.Options{
	DebounceFor: time.Second,
	RetryFor:    time.Hour,
	MaxErrors:   3,
	Timeout:     2 * time.Minute,
}

type FetchAlbumInformation struct {
	Album models.Album `queue:"model"`
}

func (FetchAlbumInformation) JobOptions() queue.Options { return lookUpOptions }

func (job FetchAlbumInformation) DebounceID() string { return job.Album.ID }

func (job FetchAlbumInformation) Handle(ctx context.Context) error {
	if err := model.Load(ctx, &job.Album, "artist"); err != nil {
		return err
	}

	_, err := encyclopedia.OfAlbum(musicbrainz.WaitForTurns(ctx, turnsWait), &job.Album)

	return err
}

type FetchArtistInformation struct {
	Artist models.Artist `queue:"model"`
}

func (FetchArtistInformation) JobOptions() queue.Options { return lookUpOptions }

func (job FetchArtistInformation) DebounceID() string { return job.Artist.ID }

func (job FetchArtistInformation) Handle(ctx context.Context) error {
	_, err := encyclopedia.OfArtist(musicbrainz.WaitForTurns(ctx, turnsWait), &job.Artist)

	return err
}
