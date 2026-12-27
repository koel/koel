// Package ticketmaster finds artists' upcoming live events.
package ticketmaster

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	clock "go.laravel.com/date"
	"go.laravel.com/httpclient"
	"go.laravel.com/rate"

	"app/models"
	"app/repositories"
	"app/services"
	"app/services/geolocation"
	"app/services/lookups"
	"app/support"
	"app/values"
)

const (
	endpoint           = "https://app.ticketmaster.com/discovery/v2"
	defaultCountryCode = "US"
	eventsLifetime     = 7 * 24 * time.Hour
	eventsFreshFor     = 24 * time.Hour
	pausedKey          = "Ticketmaster calls paused"
	rateKey            = "ticketmaster"

	nearbyArtistCount = 25
	nearbyEventLimit  = 6

	dateLayout     = "Mon, 2 Jan 2006"
	dateTimeLayout = "Mon, 2 Jan 2006, 15:04"
)

var perSecond, perDay = rate.PerSecond(4), rate.PerDay(4000)

// errBusy stops a call that would go over Ticketmaster's quota of 5 calls per second and 5,000 per day, or that
// Ticketmaster refused.
var errBusy = errors.New("ticketmaster: no call is allowed right now")

type waitsForTurnsKey struct{}

// ArtistEvent is an upcoming event of one of the artists.
type ArtistEvent struct {
	Artist models.Artist
	Event  values.LiveEvent
}

type foundEvents struct {
	Events    []values.LiveEvent `json:"events"`
	FetchedAt time.Time          `json:"fetched_at"`
}

type place struct {
	Name string `json:"name"`
}

type date struct {
	LocalDate string `json:"localDate"`
	LocalTime string `json:"localTime"`
}

type event struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	Images []struct {
		URL string `json:"url"`
	} `json:"images"`
	Dates struct {
		Start date `json:"start"`
		End   date `json:"end"`
	} `json:"dates"`
	Embedded struct {
		Venues []struct {
			Name    string `json:"name"`
			URL     string `json:"url"`
			City    place  `json:"city"`
			Country place  `json:"country"`
		} `json:"venues"`
	} `json:"_embedded"`
}

// FindEvents looks in the visitor's country first, then anywhere, and says whether the events are nearby.
func FindEvents(ctx context.Context, artist models.Artist, ip string) (events []values.LiveEvent, areNearby bool) {
	if !artist.IsStandard() {
		return nil, true
	}

	nearby := eventsIn(ctx, artist.Name(), countryCodeOfVisitor(ctx, ip))
	if len(nearby) > 0 {
		return nearby, true
	}

	return eventsIn(ctx, artist.Name(), ""), false
}

// NearbyEvents are the cached upcoming events in the visitor's country of the artists they play the most.
type NearbyEvents struct {
	Events      []ArtistEvent
	CountryCode string
	// ArtistsToLookUp names the artists whose events are missing, then those whose events are stale, each in the
	// order the visitor plays them.
	ArtistsToLookUp []string
	// IsChecking is true while the events of some of the artists are missing.
	IsChecking bool
}

// FindNearbyEvents reads only the cache, soonest events first, one per artist.
func FindNearbyEvents(ctx context.Context, viewer repositories.Viewer, ip string) (NearbyEvents, error) {
	artists, err := repositories.GetMostPlayedArtists(ctx, viewer, nearbyArtistCount)
	if err != nil || len(artists) == 0 {
		return NearbyEvents{}, err
	}

	nearby := NearbyEvents{CountryCode: countryCodeOfVisitor(ctx, ip)}
	now := clock.Now(ctx)
	var missing, stale []string

	for _, artist := range artists {
		found, isCached := cachedEvents(ctx, artist.Name(), nearby.CountryCode)
		if !isCached {
			missing = append(missing, artist.Name())
			continue
		}

		if !found.isFresh(now) {
			stale = append(stale, artist.Name())
		}

		for _, event := range found.Events {
			if isUpcoming(event, now) {
				nearby.Events = append(nearby.Events, ArtistEvent{Artist: artist.Artist, Event: event})
			}
		}
	}

	slices.SortStableFunc(nearby.Events, func(a, b ArtistEvent) int { return startOf(a.Event).Compare(startOf(b.Event)) })
	nearby.Events = firstPerArtist(nearby.Events)
	nearby.Events = nearby.Events[:min(len(nearby.Events), nearbyEventLimit)]
	if isResting(ctx) {
		return nearby, nil
	}

	nearby.ArtistsToLookUp = append(missing, stale...)
	nearby.IsChecking = len(missing) > 0

	return nearby, nil
}

// firstPerArtist keeps the first event of each artist, then an event shared by artists only once.
func firstPerArtist(events []ArtistEvent) []ArtistEvent {
	events = uniqueBy(events, func(event ArtistEvent) string { return event.Artist.ID })

	return uniqueBy(events, func(event ArtistEvent) string { return event.Event.ID })
}

func uniqueBy(events []ArtistEvent, key func(ArtistEvent) string) []ArtistEvent {
	kept := map[string]bool{}

	return slices.DeleteFunc(events, func(event ArtistEvent) bool {
		if kept[key(event)] {
			return true
		}
		kept[key(event)] = true

		return false
	})
}

// isResting reports whether Ticketmaster is paused or the day's calls are used up, without making a call.
func isResting(ctx context.Context) bool {
	if paused, err := cache.Has(ctx, pausedKey); paused || err != nil {
		return true
	}

	_, err := rate.Check(ctx, rateKey, perDay)

	return err != nil
}

// LookUpEvents fetches the events in the country of the artists whose events are missing or stale, in order. Each
// call waits for its turn within the second, and the day's quota or Ticketmaster refusing a call ends the lookups. A
// failed lookup is reported and cached as stale with no events, so that the artist is no longer being checked.
func LookUpEvents(ctx context.Context, countryCode string, artistNames []string) error {
	ctx = context.WithValue(ctx, waitsForTurnsKey{}, true)

	for _, artistName := range artistNames {
		if found, isCached := cachedEvents(ctx, artistName, countryCode); isCached && found.isFresh(clock.Now(ctx)) {
			continue
		}

		if _, err := fetchEvents(ctx, artistName, countryCode); err != nil {
			if errors.Is(err, errBusy) {
				return nil
			}

			laravel.Report(ctx, err)
			if _, err := cache.Add(ctx, eventsKey(artistName, countryCode), foundEvents{}, eventsLifetime); err != nil {
				laravel.Report(ctx, err)
			}
		}
	}

	return nil
}

// isUpcoming keeps an event until its start day is over, as the start is the venue's local time.
func isUpcoming(event values.LiveEvent, now time.Time) bool {
	start := startOf(event)
	if start.IsZero() {
		return false
	}

	year, month, day := start.Date()

	return time.Date(year, month, day+1, 0, 0, 0, 0, start.Location()).After(now)
}

func startOf(event values.LiveEvent) time.Time {
	if event.Dates.Start == nil {
		return time.Time{}
	}

	for _, layout := range []string{dateTimeLayout, dateLayout} {
		if start, err := time.Parse(layout, *event.Dates.Start); err == nil {
			return start
		}
	}

	return time.Time{}
}

func countryCodeOfVisitor(ctx context.Context, ip string) string {
	countryCode, err := geolocation.CountryCodeOf(ctx, ip)
	if err != nil {
		laravel.Report(ctx, err)
	}

	return cmp.Or(countryCode, services.From(ctx).Koel.TicketmasterDefaultCountryCode, defaultCountryCode)
}

func eventsKey(artistName, countryCode string) string {
	return support.CacheKey("Ticketmaster found events", artistName, cmp.Or(countryCode, "any country"))
}

func (found foundEvents) isFresh(now time.Time) bool {
	return now.Sub(found.FetchedAt) < eventsFreshFor
}

func cachedEvents(ctx context.Context, artistName, countryCode string) (foundEvents, bool) {
	found, isCached, err := cache.Get[foundEvents](ctx, eventsKey(artistName, countryCode))
	if err != nil {
		laravel.Report(ctx, err)
	}

	return found, isCached
}

// eventsIn finds events anywhere without a country. Stale events are fetched again, and those that aren't over kept
// when that fails.
func eventsIn(ctx context.Context, artistName, countryCode string) []values.LiveEvent {
	found, isCached := cachedEvents(ctx, artistName, countryCode)
	if isCached && found.isFresh(clock.Now(ctx)) {
		return found.Events
	}

	events, err := fetchEvents(ctx, artistName, countryCode)
	if err == nil {
		return events
	}

	if !errors.Is(err, errBusy) {
		laravel.Report(ctx, err)
	}

	now := clock.Now(ctx)

	return slices.DeleteFunc(found.Events, func(event values.LiveEvent) bool {
		return !startOf(event).IsZero() && !isUpcoming(event, now)
	})
}

func fetchEvents(ctx context.Context, artistName, countryCode string) ([]values.LiveEvent, error) {
	attractionID, err := attractionIDOf(ctx, artistName)
	if err != nil {
		return nil, err
	}

	var events []values.LiveEvent
	if attractionID != "" {
		if events, err = eventsOf(ctx, attractionID, countryCode); err != nil {
			return nil, err
		}
	}

	found := foundEvents{Events: events, FetchedAt: clock.Now(ctx)}

	return events, cache.Put(ctx, eventsKey(artistName, countryCode), found, eventsLifetime)
}

func eventsOf(ctx context.Context, attractionID, countryCode string) ([]values.LiveEvent, error) {
	query := url.Values{"attractionId": {attractionID}, "classificationName[0]": {"Music"}, "sort": {"date,asc"}}
	if countryCode != "" {
		query.Set("countryCode", countryCode)
	}

	found, err := get[struct {
		Embedded struct {
			Events []event `json:"events"`
		} `json:"_embedded"`
	}](ctx, "/events.json", query)

	var events []values.LiveEvent
	for _, event := range found.Embedded.Events {
		events = append(events, event.live())
	}

	return events, err
}

// attractionIDOf finds the attraction named exactly as the artist, ignoring case. An artist Ticketmaster doesn't
// know is remembered too, as an empty ID.
func attractionIDOf(ctx context.Context, artistName string) (string, error) {
	key := support.CacheKey("Ticketmaster attraction id", artistName)

	if known, isKnown, err := cache.Get[string](ctx, key); isKnown || err != nil {
		return known, err
	}

	found, err := get[struct {
		Embedded struct {
			Attractions []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"attractions"`
		} `json:"_embedded"`
	}](ctx, "/attractions.json", url.Values{
		"keyword": {artistName}, "size": {"5"}, "classificationName[0]": {"Music"},
	})
	if err != nil {
		return "", err
	}

	id := ""
	for _, attraction := range found.Embedded.Attractions {
		if strings.EqualFold(attraction.Name, artistName) {
			id = attraction.ID
			break
		}
	}

	return id, cache.Put(ctx, key, id, lookups.Month)
}

// get calls Ticketmaster within the quota. After Ticketmaster refuses a call, no call is made until the time it says.
func get[T any](ctx context.Context, path string, query url.Values) (T, error) {
	var nothing T

	if err := takeTurn(ctx); err != nil {
		return nothing, err
	}

	query.Set("apikey", services.From(ctx).Koel.TicketmasterAPIKey)

	found, err := httpclient.Query(query).RedactURL().Timeout(lookups.Timeout).GetJSON[T](ctx, endpoint+path)
	if refused, ok := errors.AsType[*httpclient.StatusError](err); ok && refused.Response.Status == http.StatusTooManyRequests {
		pauseUntil(ctx, refused.Response.Header.Get("Rate-Limit-Reset"))

		return found, errBusy
	}

	return found, err
}

// takeTurn gives errBusy for a call over the quota. Lookups in the background wait for a turn within the second.
func takeTurn(ctx context.Context) error {
	for {
		if paused, err := cache.Has(ctx, pausedKey); paused || err != nil {
			return cmp.Or(err, errBusy)
		}

		_, err := rate.Attempt(ctx, rateKey, perSecond, perDay)
		tooMany, isOver := errors.AsType[*rate.TooManyAttemptsError](err)
		if !isOver {
			return err
		}

		if waits, _ := ctx.Value(waitsForTurnsKey{}).(bool); !waits || tooMany.RetryAfter > time.Second {
			return errBusy
		}

		if err := sleep(ctx, tooMany.RetryAfter); err != nil {
			return err
		}
	}
}

func sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// pauseUntil takes the time in milliseconds since the Unix epoch, as Ticketmaster's Rate-Limit-Reset header has it.
func pauseUntil(ctx context.Context, reset string) {
	milliseconds, err := strconv.ParseInt(reset, 10, 64)
	if err != nil {
		return
	}

	if wait := time.UnixMilli(milliseconds).Sub(clock.Now(ctx)); wait > 0 {
		if err := cache.Put(ctx, pausedKey, true, wait); err != nil {
			laravel.Report(ctx, err)
		}
	}
}

func (event event) live() values.LiveEvent {
	live := values.LiveEvent{
		ID:    event.ID,
		Name:  event.Name,
		URL:   event.URL,
		Dates: values.LiveEventDates{Start: event.Dates.Start.format(), End: event.Dates.End.format()},
	}

	if len(event.Images) > 0 {
		live.Image = event.Images[0].URL
	}

	if len(event.Embedded.Venues) > 0 {
		venue := event.Embedded.Venues[0]
		live.Venue = values.LiveEventVenue{
			Name: venue.Name, URL: venue.URL, City: venue.City.Name, Country: venue.Country.Name,
		}
	}

	return live
}

// format leaves out a time that Ticketmaster doesn't know.
func (date date) format() *string {
	if date.LocalTime != "" {
		return reformat(time.DateTime, date.LocalDate+" "+date.LocalTime, dateTimeLayout)
	}

	return reformat(time.DateOnly, date.LocalDate, dateLayout)
}

func reformat(layout, text, wanted string) *string {
	moment, err := time.Parse(layout, text)
	if err != nil {
		return nil
	}

	return new(moment.Format(wanted))
}
