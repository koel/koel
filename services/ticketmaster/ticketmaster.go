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
	eventsLifetime     = 24 * time.Hour
	pausedKey          = "Ticketmaster calls paused"

	nearbyArtistCount         = 25
	nearbyUncachedArtistLimit = 5
	nearbyEventLimit          = 6

	dateLayout     = "Mon, 2 Jan 2006"
	dateTimeLayout = "Mon, 2 Jan 2006, 15:04"
)

// errBusy stops a call that would go over Ticketmaster's quota of 5 calls per second and 5,000 per day.
var errBusy = errors.New("ticketmaster: no call is allowed right now")

// ArtistEvent is an upcoming event of one of the artists.
type ArtistEvent struct {
	Artist models.Artist
	Event  values.LiveEvent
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

	nearby := findEventsIn(ctx, artist.Name(), countryCodeOfVisitor(ctx, ip))
	if len(nearby) > 0 {
		return nearby, true
	}

	return findEventsIn(ctx, artist.Name(), ""), false
}

// FindNearbyEvents finds the upcoming events in the visitor's country of the artists they play the most, soonest
// first. Only a few artists whose events aren't cached yet are looked up, so the list fills over a few visits.
func FindNearbyEvents(ctx context.Context, viewer repositories.Viewer, ip string) ([]ArtistEvent, error) {
	artists, err := repositories.GetMostPlayedArtists(ctx, viewer, nearbyArtistCount)
	if err != nil || len(artists) == 0 {
		return nil, err
	}

	countryCode := countryCodeOfVisitor(ctx, ip)
	now := clock.Now(ctx)
	uncachedLeft := nearbyUncachedArtistLimit
	seen := map[string]bool{}
	var found []ArtistEvent

	for _, artist := range artists {
		if !areEventsCached(ctx, artist.Name(), countryCode) {
			if uncachedLeft == 0 {
				continue
			}
			uncachedLeft--
		}

		for _, event := range findEventsIn(ctx, artist.Name(), countryCode) {
			if seen[event.ID] || !isUpcoming(event, now) {
				continue
			}
			seen[event.ID] = true
			found = append(found, ArtistEvent{Artist: artist.Artist, Event: event})
		}
	}

	slices.SortStableFunc(found, func(a, b ArtistEvent) int { return startOf(a.Event).Compare(startOf(b.Event)) })

	return found[:min(len(found), nearbyEventLimit)], nil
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
	return support.CacheKey("Ticketmaster events", artistName, cmp.Or(countryCode, "any country"))
}

func areEventsCached(ctx context.Context, artistName, countryCode string) bool {
	isCached, err := cache.Has(ctx, eventsKey(artistName, countryCode))
	if err != nil {
		laravel.Report(ctx, err)
	}

	return isCached
}

// findEventsIn finds events anywhere without a country. A failure is reported and finds none, and so does a call
// over the quota, which is tried again on the next visit.
func findEventsIn(ctx context.Context, artistName, countryCode string) []values.LiveEvent {
	events, err := cache.Remember(ctx, eventsKey(artistName, countryCode), eventsLifetime, func(ctx context.Context) ([]values.LiveEvent, error) {
		attractionID, err := attractionIDOf(ctx, artistName)
		if attractionID == "" || err != nil {
			return nil, err
		}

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
	})
	if err != nil && !errors.Is(err, errBusy) {
		laravel.Report(ctx, err)
	}

	return events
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

	if paused, err := cache.Has(ctx, pausedKey); paused || err != nil {
		return nothing, cmp.Or(err, errBusy)
	}

	if _, err := rate.Attempt(ctx, "ticketmaster", rate.PerSecond(4), rate.PerDay(4000)); err != nil {
		if _, isOver := errors.AsType[*rate.TooManyAttemptsError](err); isOver {
			return nothing, errBusy
		}

		return nothing, err
	}

	query.Set("apikey", services.From(ctx).Koel.TicketmasterAPIKey)

	found, err := httpclient.Query(query).RedactURL().Timeout(lookups.Timeout).GetJSON[T](ctx, endpoint+path)
	if refused, ok := errors.AsType[*httpclient.StatusError](err); ok && refused.Response.Status == http.StatusTooManyRequests {
		pauseUntil(ctx, refused.Response.Header.Get("Rate-Limit-Reset"))
	}

	return found, err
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
