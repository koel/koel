package feature_test

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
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

func TestNearbyEventsAreTheUpcomingOnesOfTheMostPlayedArtistsSoonestFirst(t *testing.T) {
	client := ticketmasterClient(t).TravelTo(time.Date(2027, 1, 5, 23, 0, 0, 0, time.UTC))
	inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*keyword=Radiohead*", attractionNamed("radiohead", "Radiohead")).
		Respond("*/attractions.json*keyword=Muse*", attractionNamed("muse", "Muse")).
		Respond("*/events.json*attractionId=radiohead*countryCode=VN*",
			ticketmasterEvents(
				eventOn("festival", "2027-01-07"), eventOn("radiohead-tour", "2027-01-05"), eventOn("past-tour", "2027-01-04"),
			)).
		Respond("*/events.json*attractionId=muse*countryCode=VN*",
			ticketmasterEvents(eventOn("festival", "2027-01-07"), eventOn("muse-tour", "2027-01-06")))
	user := client.Create(factories.User)
	radiohead := playedArtist(client, user, "Radiohead", 9)
	playedArtist(client, user, "Muse", 1)

	response := client.ActingAs(&user).Get("/api/nearby-events").AssertOK().AssertNothingReported().
		AssertJSONPath("2.artist", object{"id": radiohead.ID, "name": "Radiohead"})

	assertIDs(t, idsOf(response.JSON[[]identified]()), "radiohead-tour", "muse-tour", "festival")
}

func TestNearbyEventsLookUpAtMostFiveNewArtistsPerVisit(t *testing.T) {
	client := ticketmasterClient(t)
	online := inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			client.Travel(time.Second)

			return httpclienttest.JSON(object{})
		}))
	user := client.Create(factories.User)
	for i := range 7 {
		playedArtist(client, user, fmt.Sprintf("Artist %d", i), int64(i+1))
	}

	client.ActingAs(&user).Get("/api/nearby-events").AssertOK().AssertJSON([]object{})

	if searches := attractionSearches(online); searches != 5 {
		t.Errorf("%d artists were looked up", searches)
	}
}

func TestTicketmasterIsCalledAtMostFourTimesASecond(t *testing.T) {
	client := ticketmasterClient(t)
	online := inVietnam(httpclienttest.New(client).PreventStrayRequests()).
		Respond("*/attractions.json*", httpclienttest.JSON(object{}))
	user := client.Create(factories.User)
	for i := range 5 {
		playedArtist(client, user, fmt.Sprintf("Artist %d", i), int64(i+1))
	}

	client.ActingAs(&user).Get("/api/nearby-events").AssertOK().AssertNothingReported()

	if searches := attractionSearches(online); searches != 4 {
		t.Errorf("Ticketmaster was called %d times", searches)
	}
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

	tests.LogIn(client).Get("/api/nearby-events").AssertOK().AssertNothingReported().AssertJSON([]object{})
}

func TestNearbyEventsAreMissingWithoutATicketmasterKey(t *testing.T) {
	client := tests.Plus(tests.New(t))

	tests.LogIn(client).Get("/api/nearby-events").AssertNotFound()
}
