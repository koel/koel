package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/httpclient"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services/tokens"
	"app/tests"
)

func ticketmasterClient(t *testing.T) *laraveltest.Client {
	return tests.Plus(tests.New(t, laraveltest.Env(map[string]string{
		"TICKETMASTER_API_KEY": "key", "TICKETMASTER_DEFAULT_COUNTRY_CODE": "DE", "IPINFO_TOKEN": "token",
	})))
}

var foundAttractions = httpclienttest.JSON(object{"_embedded": object{"attractions": []object{
	{"id": "tribute", "name": "The Radiohead Tribute"}, {"id": "band", "name": "RADIOHEAD"},
}}})

func TestAnArtistsEventsAreLookedForInTheVisitorsCountryFirst(t *testing.T) {
	client := ticketmasterClient(t)
	online := httpclienttest.New(client).PreventStrayRequests().
		Respond("api.ipinfo.io/*", httpclienttest.JSON(object{"country_code": "VN"})).
		Respond("*/attractions.json*", foundAttractions).
		Respond("*/events.json*attractionId=band*countryCode=VN*sort=date%2Casc*", httpclienttest.JSON(object{"page": object{"totalElements": 0}})).
		Respond("*/events.json*attractionId=band*sort=date%2Casc*", httpclienttest.JSON(object{"_embedded": object{"events": []object{{
			"id": "event", "name": "Tour", "url": "https://tickets.example.com",
			"images": []object{{"url": "https://tickets.example.com/image.png"}},
			"dates": object{
				"start": object{"localDate": "2027-01-05", "localTime": "19:30:00"},
				"end":   object{"localDate": "2027-01-06"},
			},
			"_embedded": object{"venues": []object{{
				"name": "Arena", "url": "https://arena.example.com",
				"city": object{"name": "Berlin"}, "country": object{"name": "Germany"},
			}}},
		}}}}))
	user := client.Create(factories.User)
	artist := client.Create(factories.Artist.For(user, "user"), func(artist *models.Artist) { artist.StoredName = "Radiohead" })
	visitor := client.ActingAs(&user)
	path := "/api/artists/" + artist.ID + "/events"

	for range 2 {
		visitor.Get(path).AssertOK().AssertNothingReported().AssertJSON(object{
			"nearby": false,
			"events": []object{{
				"type": "live-events", "id": "event", "name": "Tour", "url": "https://tickets.example.com",
				"image": "https://tickets.example.com/image.png",
				"dates": object{"start": "Tue, 5 Jan 2027, 19:30", "end": "Wed, 6 Jan 2027"},
				"venue": object{
					"name": "Arena", "url": "https://arena.example.com", "city": "Berlin", "country": "Germany",
				},
			}},
		})
	}

	online.AssertSentCount(4)
}

func TestArtistEventsAreMissingWithoutATicketmasterKey(t *testing.T) {
	client := tests.Plus(tests.New(t))
	user := client.Create(factories.User)
	artist := client.Create(factories.Artist.For(user, "user"))

	client.ActingAs(&user).Get("/api/artists/" + artist.ID + "/events").AssertNotFound()
}

func TestWithoutTheVisitorsCountryEventsAreLookedForInTheDefaultOne(t *testing.T) {
	client := ticketmasterClient(t)
	httpclienttest.New(client).PreventStrayRequests().
		Respond("api.ipinfo.io/*", httpclienttest.Status(http.StatusForbidden)).
		Respond("*/attractions.json*", foundAttractions).
		Respond("*/events.json*countryCode=DE*", httpclienttest.JSON(object{"_embedded": object{"events": []object{{"id": "event"}}}}))
	user := client.Create(factories.User)
	artist := client.Create(factories.Artist.For(user, "user"), func(artist *models.Artist) { artist.StoredName = "Radiohead" })

	client.ActingAs(&user).Get("/api/artists/"+artist.ID+"/events").AssertOK().
		AssertJSONPath("nearby", true).
		AssertJSONPath("events.0.dates", object{"start": nil, "end": nil})
}

func TestYouTubeIsSearchedOncePerPage(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"YOUTUBE_API_KEY": "install-wide-key"}))
	videos := object{"nextPageToken": "next", "items": []object{{"id": object{"videoId": "abc"}}}}
	online := httpclienttest.New(client).PreventStrayRequests().
		Respond("www.googleapis.com/youtube/v3/search*pageToken=broken*", httpclienttest.Status(http.StatusForbidden)).
		Respond("www.googleapis.com/youtube/v3/search*q=Airbag+Radiohead*", httpclienttest.JSON(videos))
	artist := client.Create(factories.Artist, func(artist *models.Artist) { artist.StoredName = "Radiohead" })
	song := client.Create(factories.Song.For(artist, "artist"), func(song *models.Song) { song.StoredTitle = "Airbag" })
	visitor := tests.LogIn(client)
	path := "/api/youtube/search/song/" + song.ID

	visitor.Get(path).AssertOK().AssertJSON(videos)
	visitor.Get(path).AssertOK().AssertJSON(videos)
	visitor.Get(path + "?pageToken=next").AssertOK().AssertJSON(videos)
	online.AssertSentCount(2)

	visitor.Get(path + "?pageToken=broken").AssertOK().AssertJSON(object{}).
		AssertReportedWhere(func(err *httpclient.StatusError) bool {
			return !strings.Contains(err.Error(), "install-wide-key")
		})
}

func TestWithoutAYouTubeKeyNothingIsSearched(t *testing.T) {
	client := tests.New(t)
	online := httpclienttest.New(client)

	tests.LogIn(client).Get("/api/youtube/search/song/" + client.Create(factories.Song).ID).AssertOK().AssertJSON(object{})

	online.AssertNothingSent()
}

func everyAbilityToken(t *testing.T, client *laraveltest.Client) string {
	t.Helper()

	token, err := tokens.Issue(client.Context(), client.Create(factories.User), tokens.EveryAbility)
	if err != nil {
		t.Fatal(err)
	}

	return token
}

func TestASongOpensInTheITunesStoreWithTheAffiliateID(t *testing.T) {
	client := tests.New(t)
	online := httpclienttest.New(client).PreventStrayRequests().
		Respond("itunes.apple.com/search?*term=Airbag+OK+Computer+Radiohead", httpclienttest.JSON(object{"results": []object{
			{"trackViewUrl": "https://music.apple.com/us/album/x?at=other&i=1&uo=4"},
		}})).
		Respond("itunes.apple.com/search?*term=Unknown*", httpclienttest.JSON(object{"results": []object{}}))
	album := okComputer(client)
	token := everyAbilityToken(t, client)
	visit := func(query string) *webtest.Response {
		return client.WithoutRedirects().Get("/itunes/song/" + album.ID + "?" + query)
	}

	visit("q=Airbag&api_token=" + token).AssertRedirect("https://music.apple.com/us/album/x?at=1000lsGu&i=1&uo=4")
	visit("q=Unknown&api_token=" + token).AssertNotFound()
	visit("q=Unknown&api_token=" + token).AssertNotFound()
	visit("q=Airbag").AssertUnauthorized()

	online.AssertSentCount(2)
}

func TestTheITunesStoreCanBeTurnedOff(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"USE_ITUNES": "false"}))
	album := okComputer(client)
	token := everyAbilityToken(t, client)

	client.Get("/itunes/song/" + album.ID + "?q=Airbag&api_token=" + token).AssertNotFound()
}
