package feature_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	ratelimit "go.laravel.com/rate"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/services/encyclopedia"
	"app/services/images"
	"app/services/safehttp"
	"app/services/version"
	"app/tests"
)

const (
	releaseMBID      = "7bbcf8d0-9ba5-4f7f-8a4a-ac4c0ab3ddcb"
	releaseGroupMBID = "b1392450-e666-3926-a536-22c65f834433"
	artistMBID       = "a74b1b7f-71a5-4011-9441-d0b5e4122711"
)

type object = map[string]any

func pngImage(t *testing.T) httpclienttest.Response {
	t.Helper()

	cover, err := os.ReadFile(filepath.Join("testdata", "cover.png"))
	if err != nil {
		t.Fatal(err)
	}

	return httpclienttest.Text(string(cover)).WithHeader("Content-Type", "image/png")
}

func newEncyclopediaClient(t *testing.T, env map[string]string) *laraveltest.Client {
	return tests.New(t, laraveltest.FakeDisk("images"), laraveltest.Env(env))
}

func fakeMusicBrainz(t *testing.T, client *laraveltest.Client) *httpclienttest.Fake {
	t.Helper()

	return httpclienttest.New(client).PreventStrayRequests().
		Respond("musicbrainz.org/ws/2/release?*", httpclienttest.JSON(object{"releases": []object{{
			"id":            releaseMBID,
			"release-group": object{"id": releaseGroupMBID},
			"artist-credit": []object{{"artist": object{"id": artistMBID, "name": "Radiohead"}}},
		}}})).
		Respond("musicbrainz.org/ws/2/release/*inc=recordings*", httpclienttest.JSON(object{"media": []object{
			{"tracks": []object{
				{"title": "Airbag", "length": 284000, "recording": object{"id": "recording-1"}},
				{"title": "Lucky", "length": 259500, "recording": object{"id": "recording-2"}},
			}},
		}})).
		Respond("musicbrainz.org/ws/2/release/*inc=release-groups*", httpclienttest.JSON(object{
			"release-group": object{"id": releaseGroupMBID, "first-release-date": "1997-05-21"},
		})).
		Respond("musicbrainz.org/ws/2/release-group/*", httpclienttest.JSON(object{"relations": []object{
			{"type": "discogs", "url": object{"resource": "https://www.discogs.com/master/21491"}},
			{"type": "wikidata", "url": object{"resource": "https://www.wikidata.org/wiki/Q202996"}},
		}})).
		Respond("musicbrainz.org/ws/2/artist?*", httpclienttest.JSON(object{"artists": []object{{"id": artistMBID}}})).
		Respond("musicbrainz.org/ws/2/artist/*", httpclienttest.JSON(object{"relations": []object{
			{"type": "wikidata", "url": object{"resource": "https://www.wikidata.org/wiki/Q44190"}},
		}})).
		Respond("wikidata.org/wiki/Special:EntityData/Q202996", httpclienttest.JSON(object{"entities": object{
			"Q202996": object{"sitelinks": object{"enwiki": object{"title": "OK Computer"}}},
		}})).
		Respond("wikidata.org/wiki/Special:EntityData/Q44190", httpclienttest.JSON(object{"entities": object{
			"Q44190": object{
				"sitelinks": object{"enwiki": object{"title": "Radiohead"}},
				"claims": object{"P18": []object{
					{"rank": "deprecated", "mainsnak": object{"snaktype": "value", "datavalue": object{"value": "Old.jpg"}}},
					{"rank": "normal", "mainsnak": object{"snaktype": "value", "datavalue": object{"value": "First.jpg"}}},
					{"rank": "preferred", "mainsnak": object{"snaktype": "value", "datavalue": object{"value": "The band.jpg"}}},
				}},
			},
		}})).
		Respond("wikipedia.org/api/rest_v1/page/summary/*", httpclienttest.JSON(object{
			"extract":      "From Oxfordshire.",
			"extract_html": "<p>From <b>Oxfordshire</b>.<script>alert(1)</script></p>",
			"content_urls": object{"desktop": object{"page": "https://en.wikipedia.org/wiki/Page"}},
		})).
		Respond("coverartarchive.org/release/*", httpclienttest.JSON(object{"images": []object{
			{"front": false, "image": "http://coverartarchive.org/back.png"},
			{"front": true, "image": "http://coverartarchive.org/full.png", "thumbnails": object{
				"1200": "http://coverartarchive.org/front.png",
			}},
		}})).
		Respond("https://coverartarchive.org/front.png", pngImage(t)).
		Respond("commons.wikimedia.org/wiki/Special:FilePath/The%20band.jpg?width=640", pngImage(t))
}

func okComputer(client *laraveltest.Client) models.Album {
	artist := client.Create(factories.Artist, func(artist *models.Artist) { artist.StoredName = "Radiohead" })

	return client.Create(factories.Album.For(artist, "artist"), func(album *models.Album) { album.StoredName = "OK Computer" })
}

func TestAnAlbumIsLookedUpOnceInMusicBrainzAndWikipedia(t *testing.T) {
	client := newEncyclopediaClient(t, nil)
	online := fakeMusicBrainz(t, client)
	album := okComputer(client)
	titled := func(title string) models.Song {
		return client.Create(factories.Song.For(album, "album"), func(song *models.Song) { song.StoredTitle = title })
	}
	airbag := titled(" airbag ")
	lucky, luckyAgain := titled("Lucky"), titled("lucky")
	path := "/api/albums/" + album.ID + "/information"

	visitor := tests.LogIn(client)
	visitor.Get(path).AssertOK().
		AssertJSONPath("url", "https://en.wikipedia.org/wiki/Page").
		AssertJSONPath("wiki.summary", "From Oxfordshire.").
		AssertJSONPath("wiki.full", "<p>From <b>Oxfordshire</b>.</p>").
		AssertJSONPath("tracks.0.length", 284).
		AssertJSONPath("tracks.1.length", 259.5).
		AssertJSONPath("tracks.1.url", "https://musicbrainz.org/recording/recording-2").
		AssertJSONPathWhere("cover", func(cover any) bool { return strings.Contains(cover.(string), "/storage/images/") }).
		AssertNothingReported()

	client.AssertDatabaseHas("albums", db.Values{"id": album.ID, "mbid": releaseMBID, "year": 1997})
	client.AssertDatabaseHas("songs", db.Values{"id": airbag.ID, "mbid": "recording-1"})
	for _, ambiguous := range []models.Song{lucky, luckyAgain} {
		client.AssertDatabaseHas("songs", db.Values{"id": ambiguous.ID, "mbid": nil})
	}

	asked := len(online.Sent())
	visitor.Get(path).AssertOK().AssertJSONPath("url", "https://en.wikipedia.org/wiki/Page")
	online.AssertSentCount(asked)
}

func TestAnArtistIsLookedUpWithTheirPreferredImage(t *testing.T) {
	client := newEncyclopediaClient(t, nil)
	online := fakeMusicBrainz(t, client)
	artist := client.Create(factories.Artist, func(artist *models.Artist) { artist.StoredName = `"Weird Al" \ Co` })

	tests.LogIn(client).Get("/api/artists/"+artist.ID+"/information").AssertOK().
		AssertJSONPath("bio.summary", "From Oxfordshire.").
		AssertJSONPathWhere("image", func(image any) bool { return strings.Contains(image.(string), "/storage/images/") }).
		AssertNothingReported()

	client.AssertDatabaseHas("artists", db.Values{"id": artist.ID, "mbid": artistMBID})
	online.AssertSent(func(request *httpclienttest.Request) bool {
		return strings.Contains(request.URL, "query=artist%3A%22%5C%22Weird+Al%5C%22+%5C%5C+Co%22") &&
			strings.Contains(request.Header.Get("User-Agent"), "/")
	})
}

func TestAnUnknownArtistIsNotLookedUpAgain(t *testing.T) {
	client := newEncyclopediaClient(t, nil)
	online := httpclienttest.New(client).Respond("musicbrainz.org/*", httpclienttest.JSON(object{"artists": []any{}}))
	artist := client.Create(factories.Artist)
	path := "/api/artists/" + artist.ID + "/information"

	visitor := tests.LogIn(client)
	visitor.Get(path).AssertOK().
		AssertJSON(object{"url": nil, "image": nil, "bio": object{"summary": "", "full": ""}})
	if err := encyclopedia.ForgetArtist(client.Context(), artist); err != nil {
		t.Fatal(err)
	}
	visitor.Get(path).AssertOK()

	online.AssertSentCount(1)
}

func TestAFailedLookupIsTriedAgain(t *testing.T) {
	client := newEncyclopediaClient(t, nil)
	online := httpclienttest.New(client).Respond("musicbrainz.org/*", httpclienttest.Status(http.StatusInternalServerError))
	artist := client.Create(factories.Artist)
	path := "/api/artists/" + artist.ID + "/information"

	visitor := tests.LogIn(client)
	visitor.Get(path).AssertOK().
		AssertReportedWhere(func(err *httpclient.StatusError) bool { return err.Response.Status == 500 })
	if err := encyclopedia.ForgetArtist(client.Context(), artist); err != nil {
		t.Fatal(err)
	}
	visitor.Get(path).AssertOK()

	online.AssertSentCount(2)
}

func TestNobodyAsksMusicBrainzForAWhileAfterItSaidToSlowDown(t *testing.T) {
	client := newEncyclopediaClient(t, map[string]string{"QUEUE_CONNECTION": "database"})
	queuetest.New(client)
	online := httpclienttest.New(client).Respond("musicbrainz.org/*", httpclienttest.Status(http.StatusServiceUnavailable))

	visitor := tests.LogIn(client)
	for range 2 {
		visitor.Get("/api/artists/" + client.Create(factories.Artist).ID + "/information").AssertOK()
	}

	online.AssertSentCount(1)
}

func TestABusyMusicBrainzLeavesTheLookupToTheQueue(t *testing.T) {
	client := newEncyclopediaClient(t, map[string]string{
		"QUEUE_CONNECTION": "database", "LASTFM_API_KEY": "key", "LASTFM_API_SECRET": "secret",
	})
	pushed := queuetest.New(client)
	musicBrainz := services.From(client.Context())
	musicBrainz.MusicBrainzLimit = ratelimit.Per(1, 10*time.Minute)
	if _, err := ratelimit.Attempt(client.Context(), "musicbrainz requests", musicBrainz.MusicBrainzLimit); err != nil {
		t.Fatal(err)
	}
	httpclienttest.New(client).PreventStrayRequests().
		Respond("ws.audioscrobbler.com/*", httpclienttest.JSON(object{"album": object{"url": "https://www.last.fm/album"}}))
	album := okComputer(client)

	tests.LogIn(client).Get("/api/albums/"+album.ID+"/information").AssertOK().
		AssertJSONPath("url", "https://www.last.fm/album").
		AssertNothingReported()

	pushed.AssertPushed(func(job queuetest.Job[jobs.FetchAlbumInformation]) bool { return job.Job.Album.ID == album.ID })
	client.Attempt(jobs.FetchAlbumInformation{Album: album}).AssertReleased()
}

func lastFMClient(t *testing.T) *laraveltest.Client {
	return newEncyclopediaClient(t, map[string]string{
		"USE_MUSICBRAINZ": "false", "LASTFM_API_KEY": "very-secret-key", "LASTFM_API_SECRET": "secret",
	})
}

func TestLastFMsTextComesWithoutItsLinksAndFooter(t *testing.T) {
	client := lastFMClient(t)
	httpclienttest.New(client).PreventStrayRequests().
		Respond("ws.audioscrobbler.com/*", httpclienttest.JSON(object{"album": object{
			"url":   "https://www.last.fm/album",
			"image": []object{{"#text": "https://lastfm.example.com/cover.png", "size": "small"}},
			"wiki": object{
				"summary": "Third &amp; best.\nIt's <a href=\"https://www.last.fm\">Read more on Last.fm</a>.",
				"content": "Long. User-contributed text is available under the Creative Commons By-SA License; additional terms may apply.",
			},
			"tracks": object{"track": object{"name": "Airbag", "duration": "284", "url": "https://www.last.fm/track"}},
		}})).
		Respond("lastfm.example.com/cover.png", pngImage(t))
	album := okComputer(client)

	tests.LogIn(client).Get("/api/albums/"+album.ID+"/information").AssertOK().
		AssertJSONPath("wiki.summary", "Third &amp; best.<br/>\nIt&#39;s").
		AssertJSONPath("wiki.full", "Long.").
		AssertJSONPath("tracks", []object{{"title": "Airbag", "length": 284, "url": "https://www.last.fm/track"}}).
		AssertNothingReported()

	client.AssertDatabaseMissing("albums", db.Values{"id": album.ID, "cover": ""})
}

func TestAFailureNeverShowsTheAPIKey(t *testing.T) {
	client := lastFMClient(t)
	httpclienttest.New(client).Respond("ws.audioscrobbler.com/*", httpclienttest.FailedConnection())
	artist := client.Create(factories.Artist)

	tests.LogIn(client).Get("/api/artists/" + artist.ID + "/information").AssertOK().
		AssertReportedWhere(func(err *httpclient.ConnectionError) bool {
			return !strings.Contains(err.Error(), "very-secret-key")
		})
}

func TestAnImageOnTheServersOwnNetworkIsNotFetched(t *testing.T) {
	client := lastFMClient(t)
	online := httpclienttest.New(client).PreventStrayRequests().
		Respond("ws.audioscrobbler.com/*", httpclienttest.JSON(object{"album": object{
			"image": []object{{"#text": "http://169.254.169.254/latest"}},
		}}))
	album := okComputer(client)

	tests.LogIn(client).Get("/api/albums/" + album.ID + "/information").AssertOK().
		AssertReportedWhere(func(*safehttp.UnsafeURLError) bool { return true })

	online.AssertSentCount(1)
}

func TestAnImageRefusedToBrowsersIsFetchedAsKoel(t *testing.T) {
	client := newEncyclopediaClient(t, nil)
	online := httpclienttest.New(client).PreventStrayRequests().
		Respond("images.example.com/cover.png", httpclienttest.NewSequence(httpclienttest.Status(http.StatusForbidden), pngImage(t)))

	if _, err := images.StoreFromURL(client.Context(), "https://images.example.com/cover.png", images.DefaultWritingConfig); err != nil {
		t.Fatal(err)
	}

	sent := online.Sent()
	if len(sent) != 2 || !strings.HasPrefix(sent[0].Header.Get("User-Agent"), "Mozilla/") ||
		sent[1].Header.Get("User-Agent") != version.UserAgent(client.Context()) {
		t.Errorf("sent %v", sent)
	}
}

func TestACoverSetDuringTheLookupIsKept(t *testing.T) {
	client := lastFMClient(t)
	album := okComputer(client)
	httpclienttest.New(client).PreventStrayRequests().
		Respond("ws.audioscrobbler.com/*", httpclienttest.JSON(object{"album": object{
			"image": []object{{"#text": "https://lastfm.example.com/cover.png"}},
		}})).
		Respond("lastfm.example.com/cover.png", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			_, err := model.Query[models.Album]().WhereEq("id", album.ID).
				Update(client.Context(), db.Values{"cover": "own.webp"})
			if err != nil {
				t.Error(err)
			}

			return pngImage(t)
		}))

	tests.LogIn(client).Get("/api/albums/"+album.ID+"/information").AssertOK().
		AssertJSONPathWhere("cover", func(cover any) bool { return strings.HasSuffix(cover.(string), "/own.webp") })

	client.AssertDatabaseHas("albums", db.Values{"id": album.ID, "cover": "own.webp"})
	if count := storedImages(client); count != 0 {
		t.Errorf("%d images are left", count)
	}
}

func TestADescriptionReplacesTheEncyclopedias(t *testing.T) {
	client := newEncyclopediaClient(t, map[string]string{"USE_MUSICBRAINZ": "false"})
	httpclienttest.New(client).PreventStrayRequests()
	unknown := client.Create(factories.Album, func(album *models.Album) {
		album.StoredName, album.Description = models.UnknownAlbumName, new("Found in a <b>box</b>.")
	})
	plain := client.Create(factories.Album, func(album *models.Album) { album.StoredName = models.UnknownAlbumName })

	visitor := tests.LogIn(client)
	visitor.Get("/api/albums/"+unknown.ID+"/information").AssertOK().
		AssertJSONPath("wiki.full", "Found in a <b>box</b>.").
		AssertJSONPath("tracks", []any{})
	visitor.Get("/api/albums/" + plain.ID + "/information").AssertOK().AssertJSON(object{})
}

func TestArtworkIsFetchedFromSpotify(t *testing.T) {
	client := newEncyclopediaClient(t, map[string]string{
		"USE_MUSICBRAINZ": "false", "SPOTIFY_CLIENT_ID": "id", "SPOTIFY_CLIENT_SECRET": "secret",
	})
	found := object{"items": []object{{"images": []object{{"url": "https://i.scdn.co/image.png"}}}}}
	online := httpclienttest.New(client).PreventStrayRequests().
		Respond("accounts.spotify.com/api/token", httpclienttest.JSON(object{"access_token": "token"})).
		Respond("api.spotify.com/v1/search*type=artist*", httpclienttest.JSON(object{"artists": found})).
		Respond("api.spotify.com/v1/search*type=album*", httpclienttest.JSON(object{"albums": found})).
		Respond("i.scdn.co/image.png", pngImage(t))
	album := okComputer(client)

	client.Command("koel:fetch-artwork --delay=0").AssertSuccessful().
		AssertOutputContains("Radiohead OK").
		AssertOutputContains("OK Computer - Radiohead OK")

	online.AssertSentCount(5)
	for table, column := range map[string]string{"artists": "image", "albums": "cover"} {
		client.AssertDatabaseMissing(table, db.Values{column: nil}).AssertDatabaseMissing(table, db.Values{column: ""})
	}

	stored, err := model.Find[models.Album](client.Context(), album.ID)
	if err != nil {
		t.Fatal(err)
	}
	if exists, err := images.Exists(client.Context(), stored.Cover); !exists || err != nil {
		t.Errorf("the cover isn't stored: %v", err)
	}
}

func TestMissingIdentifiersAreFetched(t *testing.T) {
	client := newEncyclopediaClient(t, nil)
	online := fakeMusicBrainz(t, client)
	album := okComputer(client)

	client.Command("koel:fetch-mbids").AssertSuccessful().AssertErrorOutputContains("Looking up 1 album.")

	client.AssertDatabaseHas("albums", db.Values{"id": album.ID, "mbid": releaseMBID})
	client.AssertDatabaseHas("artists", db.Values{"id": album.ArtistID, "mbid": artistMBID})
	online.AssertNotSent(func(request *httpclienttest.Request) bool { return strings.Contains(request.URL, "/artist?") })

	client.Command("koel:fetch-mbids").AssertSuccessful().
		AssertErrorOutputContains("Every album, artist and song already has an identifier.")
}

func TestOnPlusOthersPrivateMusicIsNotLookedUp(t *testing.T) {
	client := tests.Plus(newEncyclopediaClient(t, map[string]string{"TICKETMASTER_API_KEY": "key", "YOUTUBE_API_KEY": "key"}))
	online := httpclienttest.New(client)
	song := client.Create(factories.Song)
	visitor := tests.LogIn(client)

	for _, path := range []string{
		"/api/albums/" + *song.AlbumID + "/information",
		"/api/artists/" + *song.ArtistID + "/information",
		"/api/artists/" + *song.ArtistID + "/events",
		"/api/youtube/search/song/" + song.ID,
	} {
		visitor.Get(path).AssertForbidden()
	}

	online.AssertNothingSent()
}
