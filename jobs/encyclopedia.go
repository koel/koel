package jobs

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/services/encyclopedia"
	"app/services/musicbrainz"
	"app/values"
)

const turnsWait = 30 * time.Second

// lookUpOptions let a lookup that MusicBrainz is still too busy for go back to the queue, again and again.
var lookUpOptions = queue.Options{
	DebounceFor: time.Second,
	RetryFor:    time.Hour,
	MaxErrors:   3,
	Timeout:     2 * time.Minute,
}

// LookUpAlbum gives what is known right away. The queue finds the rest when MusicBrainz is too busy. It needs the
// album's artist loaded.
func LookUpAlbum(ctx context.Context, album *models.Album) (*values.AlbumInformation, error) {
	information, busy := encyclopedia.OfAlbum(ctx, album)
	if busy == nil || !musicbrainz.CanQueueLookups(ctx) {
		return information, nil
	}

	_, err := queue.Dispatch(ctx, FetchAlbumInformation{Album: *album})

	return information, err
}

// LookUpArtist is LookUpAlbum for an artist.
func LookUpArtist(ctx context.Context, artist *models.Artist) (*values.ArtistInformation, error) {
	information, busy := encyclopedia.OfArtist(ctx, artist)
	if busy == nil || !musicbrainz.CanQueueLookups(ctx) {
		return information, nil
	}

	_, err := queue.Dispatch(ctx, FetchArtistInformation{Artist: *artist})

	return information, err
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
