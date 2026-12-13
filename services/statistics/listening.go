// Package statistics sums up what users play, and what their library holds.
package statistics

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/library"
	"app/support"
	"app/values"
)

const (
	listeningLifetime = time.Hour
	allTimeLifetime   = 7 * 24 * time.Hour
)

// Listening names songs, artists and albums by ID, so it can be cached. PreviousSummary and Discoveries are nil for
// all time.
type Listening struct {
	Summary         values.ListeningSummary      `json:"summary"`
	Songs           []values.RankedPlays         `json:"songs"`
	Artists         []values.RankedListeningTime `json:"artists"`
	AlbumCovers     map[string]string            `json:"album_covers"`
	Albums          []values.RankedListeningTime `json:"albums"`
	Genres          []values.GenreListeningTime  `json:"genres"`
	Hours           []values.HourListening       `json:"hours"`
	PreviousSummary *values.ListeningSummary     `json:"previous_summary"`
	Discoveries     *values.Discoveries          `json:"discoveries"`
	PlayedHours     []time.Time                  `json:"played_hours"`
}

func (listening Listening) SongIDs() []string {
	ids := make([]string, len(listening.Songs))
	for i, ranked := range listening.Songs {
		ids[i] = ranked.SongID
	}

	return ids
}

func (listening Listening) ArtistIDs() []string { return idsOf(listening.Artists) }

func (listening Listening) AlbumIDs() []string { return idsOf(listening.Albums) }

type changeTimes struct {
	Plays   int64 `json:"plays"`
	Library int64 `json:"library"`
}

type cachedListening struct {
	ChangedAt changeTimes `json:"changed_at"`
	Listening Listening   `json:"listening"`
}

// MarkPlaysChanged makes the user's statistics cached before now stale.
func MarkPlaysChanged(ctx context.Context, user models.User) error {
	return cache.Put(ctx, playsChangedAtKey(user), date.Now(ctx).UnixMicro(), support.Forever)
}

// ListeningOf keeps the statistics for an hour, or a week for all time, unless a play or the library changes.
func ListeningOf(ctx context.Context, user models.User, period enums.ListeningPeriod) (Listening, error) {
	changedAt, err := changeTimesOf(ctx, user)
	if err != nil {
		return Listening{}, err
	}

	key := support.CacheKey("listening overview", strconv.FormatInt(user.ID, 10), string(period))
	cached, found, err := cache.Get[cachedListening](ctx, key)
	if err != nil {
		return Listening{}, err
	}

	if found && cached.ChangedAt == changedAt {
		return cached.Listening, nil
	}

	listening, err := computeListening(ctx, user, period)
	if err != nil {
		return Listening{}, err
	}

	lifetime := listeningLifetime
	if period == enums.PeriodAllTime {
		lifetime = allTimeLifetime
	}

	return listening, cache.Put(ctx, key, cachedListening{ChangedAt: changedAt, Listening: listening}, lifetime)
}

func changeTimesOf(ctx context.Context, user models.User) (changeTimes, error) {
	playsChangedAt, _, err := cache.Get[int64](ctx, playsChangedAtKey(user))
	if err != nil {
		return changeTimes{}, err
	}

	libraryChangedAt, err := library.ChangedAt(ctx)

	return changeTimes{Plays: playsChangedAt, Library: libraryChangedAt}, err
}

func playsChangedAtKey(user models.User) string {
	return support.CacheKey("plays changed at", strconv.FormatInt(user.ID, 10))
}

func computeListening(ctx context.Context, user models.User, period enums.ListeningPeriod) (Listening, error) {
	since := period.StartsAt(date.Now(ctx))

	var listening Listening
	var err error

	if listening.Summary, err = repositories.GetListeningSummary(ctx, user, since, time.Time{}); err != nil {
		return listening, err
	}
	if listening.Songs, err = repositories.GetMostPlayedSongIDs(ctx, user, since); err != nil {
		return listening, err
	}
	if listening.Artists, err = repositories.GetMostListenedArtistIDs(ctx, user, since); err != nil {
		return listening, err
	}
	if listening.AlbumCovers, err = repositories.GetMostListenedAlbumCovers(ctx, user, since, listening.ArtistIDs()); err != nil {
		return listening, err
	}
	if listening.Albums, err = repositories.GetMostListenedAlbumIDs(ctx, user, since); err != nil {
		return listening, err
	}
	if listening.Genres, err = repositories.GetMostListenedGenres(ctx, user, since); err != nil {
		return listening, err
	}
	if listening.Hours, err = repositories.GetHourlyListening(ctx, user, since); err != nil {
		return listening, err
	}
	if listening.PlayedHours, err = repositories.GetPlayedHours(ctx, user); err != nil {
		return listening, err
	}
	if period == enums.PeriodAllTime {
		return listening, nil
	}

	return listening, compareWithEarlier(ctx, user, period, &listening)
}

func compareWithEarlier(ctx context.Context, user models.User, period enums.ListeningPeriod, listening *Listening) error {
	now := date.Now(ctx)
	since := period.StartsAt(now)

	previous, err := repositories.GetListeningSummary(ctx, user, period.PreviousStartsAt(now), since)
	if err != nil {
		return err
	}

	songCount, err := repositories.CountSongsFirstPlayedSince(ctx, user, since)
	if err != nil {
		return err
	}

	artistCount, err := repositories.CountArtistsFirstPlayedSince(ctx, user, since)
	listening.PreviousSummary = &previous
	listening.Discoveries = &values.Discoveries{SongCount: songCount, ArtistCount: artistCount}

	return err
}

func idsOf(ranked []values.RankedListeningTime) []string {
	ids := make([]string, len(ranked))
	for i, item := range ranked {
		ids[i] = item.ID
	}

	return ids
}
