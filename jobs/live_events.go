package jobs

import (
	"context"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/queue"

	"app/repositories"
	"app/services/ticketmaster"
)

// FindNearbyEvents gives the nearby events that are cached, and queues looking up those that are missing or stale
// after the response, so that a sync queue doesn't hold it up.
func FindNearbyEvents(ctx context.Context, viewer repositories.Viewer, ip string) (ticketmaster.NearbyEvents, error) {
	nearby, err := ticketmaster.FindNearbyEvents(ctx, viewer, ip)
	if err != nil || len(nearby.ArtistsToLookUp) == 0 {
		return nearby, err
	}

	job := LookUpNearbyEvents{UserID: viewer.ID, CountryCode: nearby.CountryCode, ArtistNames: nearby.ArtistsToLookUp}
	laravel.Background(ctx, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, job)

		return err
	})

	return nearby, nil
}

type LookUpNearbyEvents struct {
	UserID      int64
	CountryCode string
	ArtistNames []string
}

func (LookUpNearbyEvents) JobOptions() queue.Options {
	return queue.Options{UniqueFor: 10 * time.Minute, Timeout: 5 * time.Minute}
}

func (job LookUpNearbyEvents) UniqueID() string {
	return strconv.FormatInt(job.UserID, 10) + " " + job.CountryCode
}

func (job LookUpNearbyEvents) Handle(ctx context.Context) error {
	return ticketmaster.LookUpEvents(ctx, job.CountryCode, job.ArtistNames)
}
