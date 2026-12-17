package scrobbles

import (
	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/events"
	"app/http/requests"
	"app/http/subsonicapi"
	"app/jobs"
	"app/models"
	"app/repositories"
	"app/services/plays"
	"app/services/scrobbling"
	"app/services/viewers"
)

// Store counts plays, or only tells the connected services what plays now when it isn't a submission.
func Store(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicScrobble](r)
	if err != nil {
		return web.Fail(err)
	}

	songs, err := getSongs(r, input.SongIDs)
	if err != nil {
		return web.Fail(err)
	}

	for i, id := range input.SongIDs {
		song, isAccessible := songs[id]
		if !isAccessible {
			continue
		}

		if input.IsSubmission() {
			err = register(r, song, timestampOf(r, input.Times, i))
		} else {
			err = event.Dispatch(r, events.PlaybackStarted{User: *r.User[models.User](), Song: song})
		}
		if err != nil {
			return web.Fail(err)
		}
	}

	return subsonicapi.OK(r)
}

func getSongs(r *web.Request, ids []string) (map[string]models.Song, error) {
	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return nil, err
	}

	found, err := repositories.GetAccessibleSongs(r, viewer, ids)
	if err != nil {
		return nil, err
	}

	songs := make(map[string]models.Song, len(found))
	for _, song := range found {
		songs[song.ID] = song
	}

	return songs, nil
}

func register(r *web.Request, song models.Song, timestamp int64) error {
	user := *r.User[models.User]()
	if _, _, err := plays.Register(r, user, song); err != nil {
		return err
	}

	if !song.IsScrobbleable() || !scrobbling.IsConnected(r, user) {
		return nil
	}

	_, err := queue.Dispatch(r, jobs.Scrobble{User: user, Song: song, Timestamp: timestamp})

	return err
}

// timestampOf takes the last time for the songs after it, as clients may send one time for all.
func timestampOf(r *web.Request, times []int64, index int) int64 {
	if len(times) == 0 {
		return date.Now(r).Unix()
	}

	return times[min(index, len(times)-1)] / 1000
}
