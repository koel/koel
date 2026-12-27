package feature_test

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func playedArtist(client *laraveltest.Client, user models.User, name string, count int64) models.Artist {
	artist := client.Create(factories.Artist.For(user, "user"), func(artist *models.Artist) { artist.StoredName = name })
	album := client.Create(factories.Album.For(user, "user").For(artist, "artist"))
	play(client, user, songOn(client, album, artist, func(song *models.Song) { song.OwnerID = new(user.ID) }), count)

	return artist
}

func attractionNamed(id, name string) httpclienttest.Response {
	return httpclienttest.JSON(object{"_embedded": object{"attractions": []object{{"id": id, "name": name}}}})
}

func ticketmasterEvents(events ...object) httpclienttest.Response {
	return httpclienttest.JSON(object{"_embedded": object{"events": events}})
}

func eventOn(id, day string) object {
	return object{"id": id, "dates": object{"start": object{"localDate": day, "localTime": "20:00:00"}}}
}

func attractionSearches(online *httpclienttest.Fake) int {
	count := 0
	for _, request := range online.Sent() {
		if strings.Contains(request.URL, "/attractions.json") {
			count++
		}
	}

	return count
}

func inVietnam(online *httpclienttest.Fake) *httpclienttest.Fake {
	return online.Respond("api.ipinfo.io/*", httpclienttest.JSON(object{"country_code": "VN"}))
}

type nearbyEvents struct {
	Events []identified `json:"events"`
}

func assertLookedUp(t *testing.T, pushed *queuetest.Fake, artistNames ...string) {
	t.Helper()

	pushed.AssertPushed(func(job queuetest.Job[jobs.LookUpNearbyEvents]) bool {
		return job.Job.CountryCode == "VN" && slices.Equal(job.Job.ArtistNames, artistNames)
	})
}

func TestNearbyEventsAreTheUpcomingOnesOfTheMostPlayedArtistsSoonestFirst(t *testing.T) {
	client := ticketmasterClient(t).TravelTo(time.Date(2027, 1, 5, 23, 0, 0, 0, time.UTC))
	inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*keyword=Radiohead*", attractionNamed("radiohead", "Radiohead")).
		Respond("*/attractions.json*keyword=Muse*", attractionNamed("muse", "Muse")).
		Respond("*/events.json*attractionId=radiohead*countryCode=VN*",
			ticketmasterEvents(
				eventOn("festival", "2027-01-07"), eventOn("past-tour", "2027-01-04"),
			)).
		Respond("*/events.json*attractionId=muse*countryCode=VN*",
			ticketmasterEvents(eventOn("festival", "2027-01-07"), eventOn("muse-tour", "2027-01-06")))
	user := client.Create(factories.User)
	radiohead := playedArtist(client, user, "Radiohead", 9)
	playedArtist(client, user, "Muse", 1)
	visitor := client.ActingAs(&user)

	visitor.Get("/api/nearby-events").AssertOK().AssertJSON(object{"events": []object{}, "checking": true})
	pushed := queuetest.New(client)

	response := visitor.Get("/api/nearby-events").AssertOK().AssertNothingReported().
		AssertJSONPath("checking", false).
		AssertJSONPath("events.1.artist", object{"id": radiohead.ID, "name": "Radiohead"})

	assertIDs(t, idsOf(response.JSON[nearbyEvents]().Events), "muse-tour", "festival")
	pushed.AssertNothingPushed()
}

func TestNearbyEventsShowOnlyTheSoonestOfAnArtist(t *testing.T) {
	client := ticketmasterClient(t).TravelTo(time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC))
	inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*keyword=Radiohead*", attractionNamed("radiohead", "Radiohead")).
		Respond("*/events.json*attractionId=radiohead*countryCode=VN*",
			ticketmasterEvents(eventOn("hanoi", "2027-01-09"), eventOn("saigon", "2027-01-06"), eventOn("hue", "2027-01-08")))
	user := client.Create(factories.User)
	playedArtist(client, user, "Radiohead", 1)
	visitor := client.ActingAs(&user)
	visitor.Get("/api/nearby-events").AssertOK()

	response := visitor.Get("/api/nearby-events").AssertOK().AssertNothingReported()

	assertIDs(t, idsOf(response.JSON[nearbyEvents]().Events), "saigon")
}

func TestNearbyEventsShowASharedEventUnderAnotherArtistWhenItsFirstArtistPlaysSooner(t *testing.T) {
	client := ticketmasterClient(t).TravelTo(time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC))
	inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*keyword=Radiohead*", attractionNamed("radiohead", "Radiohead")).
		Respond("*/attractions.json*keyword=Muse*", attractionNamed("muse", "Muse")).
		Respond("*/events.json*attractionId=radiohead*",
			ticketmasterEvents(eventOn("radiohead-solo", "2027-01-06"), eventOn("festival", "2027-01-08"))).
		Respond("*/events.json*attractionId=muse*", ticketmasterEvents(eventOn("festival", "2027-01-08")))
	user := client.Create(factories.User)
	radiohead := playedArtist(client, user, "Radiohead", 2)
	muse := playedArtist(client, user, "Muse", 1)
	visitor := client.ActingAs(&user)
	visitor.Get("/api/nearby-events").AssertOK()

	response := visitor.Get("/api/nearby-events").AssertOK().AssertNothingReported()

	var shown []string
	for _, event := range response.JSON[struct {
		Events []struct {
			ID     string     `json:"id"`
			Artist identified `json:"artist"`
		} `json:"events"`
	}]().Events {
		shown = append(shown, event.ID+" of "+event.Artist.ID)
	}
	assertIDs(t, shown, "radiohead-solo of "+radiohead.ID, "festival of "+muse.ID)
}

func TestNearbyEventsAreLookedUpInTheBackground(t *testing.T) {
	client := ticketmasterClient(t)
	inVietnam(httpclienttest.New(client).PreventStrayRequests())
	pushed := queuetest.New(client)
	user := client.Create(factories.User)
	playedArtist(client, user, "Muse", 1)
	playedArtist(client, user, "Radiohead", 9)

	client.ActingAs(&user).Get("/api/nearby-events").AssertOK().
		AssertJSON(object{"events": []object{}, "checking": true})

	assertLookedUp(t, pushed, "Radiohead", "Muse")
}

func TestStaleNearbyEventsAreShownAndLookedUpAfterTheMissingOnes(t *testing.T) {
	client := ticketmasterClient(t).TravelTo(time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC))
	inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*keyword=Radiohead*", attractionNamed("radiohead", "Radiohead")).
		Respond("*/events.json*attractionId=radiohead*", ticketmasterEvents(eventOn("radiohead-tour", "2027-02-01")))
	user := client.Create(factories.User)
	playedArtist(client, user, "Radiohead", 9)
	visitor := client.ActingAs(&user)
	visitor.Get("/api/nearby-events").AssertOK()
	playedArtist(client, user, "Muse", 1)
	pushed := queuetest.New(client)

	response := client.Travel(2*24*time.Hour).ActingAs(&user).Get("/api/nearby-events").AssertOK().
		AssertJSONPath("checking", true)

	assertIDs(t, idsOf(response.JSON[nearbyEvents]().Events), "radiohead-tour")
	assertLookedUp(t, pushed, "Muse", "Radiohead")
}

func TestNearbyEventsWaitForTheirTurnsInTheBackground(t *testing.T) {
	client := ticketmasterClient(t)
	online := inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*", httpclienttest.JSON(object{}))
	user := client.Create(factories.User)
	for i := range 6 {
		playedArtist(client, user, fmt.Sprintf("Artist %d", i), int64(i+1))
	}
	visitor := client.ActingAs(&user)

	visitor.Get("/api/nearby-events").AssertOK().AssertNothingReported()

	if searches := attractionSearches(online); searches != 6 {
		t.Errorf("%d artists were looked up", searches)
	}
	visitor.Get("/api/nearby-events").AssertOK().AssertJSONPath("checking", false)
}

func TestNearbyEventLookupsStopWhenTicketmasterRefusesACall(t *testing.T) {
	client := ticketmasterClient(t)
	reset := strconv.FormatInt(client.Now().Add(time.Hour).UnixMilli(), 10)
	online := inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*", httpclienttest.Status(http.StatusTooManyRequests).WithHeader("Rate-Limit-Reset", reset))
	user := client.Create(factories.User)
	for i := range 3 {
		playedArtist(client, user, fmt.Sprintf("Artist %d", i), int64(i+1))
	}

	client.ActingAs(&user).Get("/api/nearby-events").AssertOK().AssertNothingReported()

	if searches := attractionSearches(online); searches != 1 {
		t.Errorf("Ticketmaster was called %d times", searches)
	}
}

func TestNearbyEventsAreNotCheckedWhileTicketmasterIsPaused(t *testing.T) {
	client := ticketmasterClient(t)
	reset := strconv.FormatInt(client.Now().Add(time.Hour).UnixMilli(), 10)
	inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*", httpclienttest.Status(http.StatusTooManyRequests).WithHeader("Rate-Limit-Reset", reset))
	user := client.Create(factories.User)
	playedArtist(client, user, "Radiohead", 1)
	visitor := client.ActingAs(&user)
	visitor.Get("/api/nearby-events").AssertOK()
	pushed := queuetest.New(client)

	visitor.Get("/api/nearby-events").AssertOK().AssertJSON(object{"events": []object{}, "checking": false})

	pushed.AssertNothingPushed()
}

func TestFailedNearbyEventLookupsAreNoLongerChecked(t *testing.T) {
	client := ticketmasterClient(t)
	online := inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*", httpclienttest.Status(http.StatusInternalServerError))
	user := client.Create(factories.User)
	playedArtist(client, user, "Radiohead", 2)
	playedArtist(client, user, "Muse", 1)
	visitor := client.ActingAs(&user)

	visitor.Get("/api/nearby-events").AssertOK()

	if searches := attractionSearches(online); searches != 2 {
		t.Errorf("Ticketmaster was called %d times", searches)
	}
	visitor.Get("/api/nearby-events").AssertOK().AssertJSONPath("checking", false)
}

func TestTicketmasterIsCalledAtMostFourTimesASecond(t *testing.T) {
	client := ticketmasterClient(t).Freeze()
	online := inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*", httpclienttest.JSON(object{}))
	user := client.Create(factories.User)
	visitor := client.ActingAs(&user)
	for i := range 5 {
		artist := client.Create(factories.Artist.For(user, "user"), func(artist *models.Artist) {
			artist.StoredName = fmt.Sprintf("Artist %d", i)
		})
		visitor.Get("/api/artists/" + artist.ID + "/events").AssertOK().AssertNothingReported()
	}

	if searches := attractionSearches(online); searches != 4 {
		t.Errorf("Ticketmaster was called %d times", searches)
	}
}

func TestStaleArtistEventsAreShownWhenTicketmasterFails(t *testing.T) {
	client := ticketmasterClient(t).TravelTo(time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC))
	inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*", attractionNamed("radiohead", "Radiohead")).
		Respond("*/events.json*", httpclienttest.NewSequence(ticketmasterEvents(eventOn("radiohead-tour", "2027-02-01"))).
			WhenEmpty(httpclienttest.Status(http.StatusInternalServerError)))
	user := client.Create(factories.User)
	artist := client.Create(factories.Artist.For(user, "user"), func(artist *models.Artist) { artist.StoredName = "Radiohead" })
	path := "/api/artists/" + artist.ID + "/events"
	client.ActingAs(&user).Get(path).AssertOK()

	response := client.Travel(2*24*time.Hour).ActingAs(&user).Get(path).AssertOK().AssertJSONPath("nearby", true)

	assertIDs(t, idsOf(response.JSON[nearbyEvents]().Events), "radiohead-tour")
}

func TestPastArtistEventsAreLeftOutWhenTicketmasterFails(t *testing.T) {
	client := ticketmasterClient(t).TravelTo(time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC))
	inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*", attractionNamed("radiohead", "Radiohead")).
		Respond("*/events.json*", httpclienttest.NewSequence(ticketmasterEvents(
			eventOn("radiohead-past", "2027-01-02"), object{"id": "radiohead-undated"}, eventOn("radiohead-tour", "2027-02-01"),
		)).WhenEmpty(httpclienttest.Status(http.StatusInternalServerError)))
	user := client.Create(factories.User)
	artist := client.Create(factories.Artist.For(user, "user"), func(artist *models.Artist) { artist.StoredName = "Radiohead" })
	path := "/api/artists/" + artist.ID + "/events"
	client.ActingAs(&user).Get(path).AssertOK()

	response := client.Travel(2 * 24 * time.Hour).ActingAs(&user).Get(path).AssertOK()

	assertIDs(t, idsOf(response.JSON[nearbyEvents]().Events), "radiohead-undated", "radiohead-tour")
}

func TestTicketmasterIsLeftAloneUntilItsResetTimeAfterRefusingACall(t *testing.T) {
	client := ticketmasterClient(t)
	reset := strconv.FormatInt(client.Now().Add(time.Hour).UnixMilli(), 10)
	online := inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*", httpclienttest.Status(http.StatusTooManyRequests).WithHeader("Rate-Limit-Reset", reset))
	user := client.Create(factories.User)
	artist := client.Create(factories.Artist.For(user, "user"), func(artist *models.Artist) { artist.StoredName = "Radiohead" })
	visitor := client.ActingAs(&user)
	path := "/api/artists/" + artist.ID + "/events"

	visitor.Get(path).AssertOK()
	visitor.Get(path).AssertOK()
	if searches := attractionSearches(online); searches != 1 {
		t.Fatalf("Ticketmaster was called %d times while paused", searches)
	}

	client.Travel(2 * time.Hour)
	visitor.Get(path).AssertOK()

	if attractionSearches(online) == 1 {
		t.Error("Ticketmaster was not called after the pause")
	}
}

func TestAnArtistTicketmasterDoesNotKnowIsLookedUpOnce(t *testing.T) {
	client := ticketmasterClient(t)
	online := inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*", httpclienttest.JSON(object{}))
	user := client.Create(factories.User)
	artist := client.Create(factories.Artist.For(user, "user"), func(artist *models.Artist) { artist.StoredName = "Radiohead" })

	client.ActingAs(&user).Get("/api/artists/"+artist.ID+"/events").AssertOK().AssertJSONPath("events", []object{})

	if searches := attractionSearches(online); searches != 1 {
		t.Errorf("the artist was looked up %d times", searches)
	}
}

func TestNearbyEventsDoNotLocateAVisitorWhoHasPlayedNothing(t *testing.T) {
	client := ticketmasterClient(t)
	httpclienttest.New(client).PreventStrayRequests()

	tests.LogIn(client).Get("/api/nearby-events").AssertOK().AssertNothingReported().
		AssertJSON(object{"events": []object{}, "checking": false})
}

func TestNearbyEventsAreMissingWithoutATicketmasterKey(t *testing.T) {
	client := tests.Plus(tests.New(t))

	tests.LogIn(client).Get("/api/nearby-events").AssertNotFound()
}
