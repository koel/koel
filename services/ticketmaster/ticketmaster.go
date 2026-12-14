// Package ticketmaster finds artists' upcoming live events.
package ticketmaster

import (
	"cmp"
	"context"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/httpclient"

	"app/models"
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
)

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

	if services.From(ctx).Koel.TicketmasterAPIKey == "" {
		return nil, false
	}

	nearby := findEventsIn(ctx, artist.Name(), countryCodeOfVisitor(ctx, ip))
	if len(nearby) > 0 {
		return nearby, true
	}

	return findEventsIn(ctx, artist.Name(), ""), false
}

func countryCodeOfVisitor(ctx context.Context, ip string) string {
	countryCode, err := geolocation.CountryCodeOf(ctx, ip)
	if err != nil {
		laravel.Report(ctx, err)
	}

	return cmp.Or(countryCode, services.From(ctx).Koel.TicketmasterDefaultCountryCode, defaultCountryCode)
}

// findEventsIn finds events anywhere without a country. A failure is reported and finds none.
func findEventsIn(ctx context.Context, artistName, countryCode string) []values.LiveEvent {
	key := support.CacheKey("Ticketmaster events", artistName, cmp.Or(countryCode, "any country"))

	events, err := cache.Remember(ctx, key, eventsLifetime, func(ctx context.Context) ([]values.LiveEvent, error) {
		attractionID, err := attractionIDOf(ctx, artistName)
		if attractionID == "" || err != nil {
			return nil, err
		}

		query := url.Values{"attractionId": {attractionID}, "classificationName[0]": {"Music"}}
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
	if err != nil {
		laravel.Report(ctx, err)
	}

	return events
}

// attractionIDOf finds the attraction named exactly as the artist, ignoring case. Only a found one is remembered.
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

	for _, attraction := range found.Embedded.Attractions {
		if strings.EqualFold(attraction.Name, artistName) {
			return attraction.ID, cache.Put(ctx, key, attraction.ID, lookups.Month)
		}
	}

	return "", nil
}

func get[T any](ctx context.Context, path string, query url.Values) (T, error) {
	query.Set("apikey", services.From(ctx).Koel.TicketmasterAPIKey)

	return httpclient.Query(query).RedactURL().Timeout(lookups.Timeout).GetJSON[T](ctx, endpoint+path)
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
		return reformat(time.DateTime, date.LocalDate+" "+date.LocalTime, "Mon, 2 Jan 2006, 15:04")
	}

	return reformat(time.DateOnly, date.LocalDate, "Mon, 2 Jan 2006")
}

func reformat(layout, text, wanted string) *string {
	moment, err := time.Parse(layout, text)
	if err != nil {
		return nil
	}

	return new(moment.Format(wanted))
}
